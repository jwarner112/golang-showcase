package devtools

import (
	"context"
	"fmt"

	cli "github.com/urfave/cli/v3"
)

var (
	CommandDevTools = &cli.Command{
		Name:        `dev-tools`,
		Aliases:     []string{`dt`},
		Description: `a collection of tools used to support development of the application`,
		Commands: []*cli.Command{
			cmdHelloWorld,
		},
	}

	cmdHelloWorld = &cli.Command{
		Name:        `hello-world`,
		Aliases:     []string{`hw`},
		Description: `prints a simple "Hello, World!"`,
		Action: func(_ context.Context, _ *cli.Command) error {
			fmt.Println(`Hello, World!`)
			return nil
		},
	}
)
