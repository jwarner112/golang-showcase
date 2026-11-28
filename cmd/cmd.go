package cmd

import (
	"github.com/jwarner112/showcase/cmd/devtools"

	cli "github.com/urfave/cli/v3"
)

var (
	App = &cli.Command{
		Commands: []*cli.Command{
			devtools.CommandDevTools,
		},
	}
)
