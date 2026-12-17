group "default" {
  targets = ["image"]
}

target "image" {
  context   = "runner"
  platforms = ["linux/amd64", "linux/arm64"]
}
