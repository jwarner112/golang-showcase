package cmd

import (
	"github.com/jwarner112/golang-showcase/cmd/devtools"

	cli "github.com/urfave/cli/v3"
)

var (
	App = &cli.Command{
		Commands: []*cli.Command{
			devtools.CommandDevTools,
		},
	}
)
