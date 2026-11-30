package devtools

import (
	"context"
	"fmt"

	cli "github.com/urfave/cli/v3"

	"github.com/jwarner112/golang-showcase/internal/config"
)

var (
	CommandDevTools = &cli.Command{
		Name:        `dev-tools`,
		Aliases:     []string{`dt`},
		Description: `a collection of tools used to support development of the application`,
		Commands: []*cli.Command{
			cmdHelloWorld,
			cmdDatabaseSummary,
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

	cmdDatabaseSummary = &cli.Command{
		Name:        `database-summary`,
		Aliases:     []string{`dbs`},
		Description: `a custom printout of some general facts regarding the database`,
		Action: func(ctx context.Context, c *cli.Command) error {
			cfg := config.Must(ctx)
			_ = cfg // TODO

			return nil
		},
	}
)
