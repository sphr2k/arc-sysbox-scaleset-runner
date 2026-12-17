package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"

	"github.com/actions/scaleset"
	"github.com/actions/scaleset/listener"
	"github.com/google/uuid"
	dockerclient "github.com/moby/moby/client"
	"github.com/spf13/cobra"
)

func init() {
	flags := cmd.Flags()
	flags.StringSliceVar(&cfg.RegistrationURLs, "url", nil, "REQUIRED: URL where to register a scale set, one per repo (e.g. https://github.com/org/repo). Repeat or comma-separate for several.")
	flags.IntVar(&cfg.MaxRunners, "max-runners", 10, "Maximum number of runners, across all scale sets")
	flags.IntVar(&cfg.MinRunners, "min-runners", 0, "Minimum number of runners")
	flags.StringVar(&cfg.ScaleSetName, "name", "", "REQUIRED: Name of your scale set")
	flags.StringSliceVar(&cfg.Labels, "labels", nil, "Labels for workflow targeting (comma-separated or repeated). Defaults to --name if not provided.")
	flags.StringVar(&cfg.RunnerGroup, "runner-group", scaleset.DefaultRunnerGroup, "Name of the runner group your scale set should belong to")
	flags.StringVar(&cfg.GitHubApp.ClientID, "app-client-id", "", "GitHub App client id")
	flags.Int64Var(&cfg.GitHubApp.InstallationID, "app-installation-id", 0, "GitHub App installation ID")
	flags.StringVar(&cfg.GitHubApp.PrivateKey, "app-private-key", "", "GitHub App private key")
	flags.StringVar(&cfg.GitHubAppKeyFile, "app-private-key-file", "", "File with the GitHub App private key (keeps it out of process arguments)")
	flags.StringVar(&cfg.Token, "token", "", "Personal access token (can be used in place of a GitHub App, although not recommended)")
	flags.StringVar(&cfg.Runner.Image, "runner-image", "", "REQUIRED: Runner image (see runner/Dockerfile)")
	flags.StringVar(&cfg.Runner.Runtime, "runtime", "sysbox-runc", "OCI runtime for runner containers")
	flags.StringVar(&cfg.Runner.CacheDir, "cache-dir", "/data/cache", "Host dir shared by all runners, mounted at /cache")
	flags.StringVar(&cfg.Runner.WorkDir, "work-dir", "/data/work", "Host dir with one workspace per runner, removed after the job")
	flags.Float64Var(&cfg.Runner.CPUs, "cpus", 2, "CPU limit per runner")
	flags.Int64Var(&cfg.Runner.MemoryMiB, "memory-mib", 8192, "Memory limit per runner in MiB")
	flags.StringVar(&cfg.LogLevel, "log-level", "info", "Logging level (debug, info, warn, error)")
	flags.StringVar(&cfg.LogFormat, "log-format", "text", "Logging format (text, json). If invalid value is provided, defaults to no logs.")

	if err := cmd.MarkFlagRequired("url"); err != nil {
		panic(err)
	}
	if err := cmd.MarkFlagRequired("runner-image"); err != nil {
		panic(err)
	}
	if err := cmd.MarkFlagRequired("name"); err != nil {
		panic(err)
	}
}

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, c Config) error {
	// Ensure that the config is valid
	if err := c.Validate(); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	logger := c.Logger()

	dockerClient, err := dockerclient.New(dockerclient.FromEnv)
	if err != nil {
		return fmt.Errorf("failed to create docker client: %w", err)
	}

	logger.Info(
		"Pulling runner image",
		slog.String("image", c.Runner.Image),
	)
	// Pull the runner image unless it was built locally on the host.
	if _, err := dockerClient.ImageInspect(ctx, c.Runner.Image); err != nil {
		pull, err := dockerClient.ImagePull(ctx, c.Runner.Image, dockerclient.ImagePullOptions{})
		if err != nil {
			return fmt.Errorf("failed to pull runner image: %w", err)
		}
		if err := pull.Wait(ctx); err != nil {
			return fmt.Errorf("failed to pull runner image: %w", err)
		}
	}

	// All scale sets share one host, so they share one runner limit.
	shared := newCapacity(c.MaxRunners)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Run one scale set per URL. The first real error cancels the others.
	errs := make(chan error, len(c.RegistrationURLs))
	for _, registrationURL := range c.RegistrationURLs {
		go func() {
			err := runScaleSet(ctx, c, registrationURL, dockerClient, shared, logger)
			if err != nil {
				cancel()
			}
			errs <- err
		}()
	}

	var firstErr error
	for range c.RegistrationURLs {
		if err := <-errs; err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// runScaleSet registers a scale set for registrationURL and serves it until ctx is done.
func runScaleSet(ctx context.Context, c Config, registrationURL string, dockerClient *dockerclient.Client, shared *capacity, logger *slog.Logger) error {
	repo, err := repoName(registrationURL)
	if err != nil {
		return err
	}
	logger = logger.With(slog.String("repo", repo))

	// Create a new scaleset scalesetClient
	scalesetClient, err := c.ScalesetClient(registrationURL)
	if err != nil {
		return fmt.Errorf("failed to create scaleset client: %w", err)
	}

	// Get the runner group ID of the chosen runner group
	var runnerGroupID int
	switch c.RunnerGroup {
	case scaleset.DefaultRunnerGroup:
		runnerGroupID = 1
	default:
		runnerGroup, err := scalesetClient.GetRunnerGroupByName(ctx, c.RunnerGroup)
		if err != nil {
			return fmt.Errorf("failed to get runner group ID: %w", err)
		}
		runnerGroupID = runnerGroup.ID
	}

	// Reuse the scale set if it already exists: a host that was rebuilt or a
	// controller that was killed leaves it behind, and jobs queued for it stay
	// assigned across restarts. It is never deleted on exit for the same reason.
	desired := &scaleset.RunnerScaleSet{
		Name:          c.ScaleSetName,
		RunnerGroupID: runnerGroupID,
		Labels:        c.BuildLabels(),
		RunnerSetting: scaleset.RunnerSetting{
			DisableUpdate: true,
		},
	}
	scaleSet, err := scalesetClient.GetRunnerScaleSet(ctx, runnerGroupID, c.ScaleSetName)
	if err != nil {
		return fmt.Errorf("failed to look up runner scale set: %w", err)
	}
	if scaleSet == nil {
		scaleSet, err = scalesetClient.CreateRunnerScaleSet(ctx, desired)
		if err != nil {
			return fmt.Errorf("failed to create runner scale set: %w", err)
		}
		logger.Info("Created runner scale set", slog.Int("scaleSetID", scaleSet.ID))
	} else {
		scaleSet, err = scalesetClient.UpdateRunnerScaleSet(ctx, scaleSet.ID, desired)
		if err != nil {
			return fmt.Errorf("failed to update runner scale set: %w", err)
		}
		logger.Info("Reusing runner scale set", slog.Int("scaleSetID", scaleSet.ID))
	}

	// Set the user agent for the scaleset client now that we have the scale set ID
	scalesetClient.SetSystemInfo(systemInfo(scaleSet.ID))

	// Get the name of the client which will be used as the owner
	hostname, err := os.Hostname()
	if err != nil {
		hostname = uuid.NewString()
		logger.Info("Failed to get hostname, fallback to uuid", "uuid", hostname, "error", err)
	}

	sessionClient, err := scalesetClient.MessageSessionClient(ctx, scaleSet.ID, hostname)
	if err != nil {
		return fmt.Errorf("failed to create message session client: %w", err)
	}
	defer func() { _ = sessionClient.Close(context.Background()) }()

	logger.Info("Initializing listener")
	listener, err := listener.New(sessionClient, listener.Config{
		ScaleSetID: scaleSet.ID,
		MaxRunners: c.MaxRunners,
		Logger:     logger.WithGroup("listener"),
	})
	if err != nil {
		return fmt.Errorf("failed to create listener: %w", err)
	}

	scaler := &Scaler{
		logger: logger.WithGroup("scaler"),
		runners: runnerState{
			idle: make(map[string]string),
			busy: make(map[string]string),
		},
		runner:         c.Runner,
		repo:           repo,
		capacity:       shared,
		minRunners:     c.MinRunners,
		maxRunners:     c.MaxRunners,
		dockerClient:   dockerClient,
		scalesetClient: scalesetClient,
		sessionClient:  sessionClient,
		scaleSetID:     scaleSet.ID,
	}

	defer scaler.shutdown(context.WithoutCancel(ctx))

	logger.Info("Starting listener")
	if err := listener.Run(ctx, scaler); !errors.Is(err, context.Canceled) {
		return fmt.Errorf("listener run failed: %w", err)
	}
	return nil
}

var cfg Config

var cmd = &cobra.Command{
	Use:     "arc-sysbox-scaleset-runner",
	Short:   "Ephemeral GitHub Actions runners in Sysbox containers (spike)",
	Version: "development",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := signal.NotifyContext(cmd.Context(), os.Interrupt)
		defer cancel()

		if err := cfg.Validate(); err != nil {
			return fmt.Errorf("invalid configuration: %w", err)
		}

		return run(ctx, cfg)
	},
}
