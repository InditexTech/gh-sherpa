package main

import (
	"github.com/InditexTech/gh-sherpa/cmd"
	"github.com/InditexTech/gh-sherpa/pkg/metadata"
)

var version = "Development Build"

func main() {
	metadata.Version = version
	cmd.SetVersion(version)
	cmd.Execute()
}
