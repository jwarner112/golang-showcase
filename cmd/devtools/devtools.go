package devtools

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jedib0t/go-pretty/v6/table"
	cli "github.com/urfave/cli/v3"

	"github.com/jwarner112/golang-showcase/internal/config"
	"github.com/jwarner112/golang-showcase/internal/datastore/db"
	"github.com/jwarner112/golang-showcase/internal/wellknown"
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
		Aliases:     []string{`dbstats`},
		Description: `a custom printout of some general facts regarding the database`,
		Action: func(ctx context.Context, c *cli.Command) error {
			cfg := config.Must(ctx)

			// 1 - Create connection to database

			poolConfig, err := pgxpool.ParseConfig(cfg.DbURL)
			if err != nil {
				return fmt.Errorf("%w: %w", wellknown.ErrBadDbUrl, err)
			}

			pool, err := db.NewPool(ctx, poolConfig)
			if err != nil {
				return err
			}
			defer pool.Close()

			q := db.New(pool)

			// 2 - Load and print records

			t := table.NewWriter()
			t.SetStyle(table.StyleLight)
			t.AppendHeader(table.Row{"entity", "count", "newest", "oldest"})

			actors, err := q.GetActorSummary(ctx)
			if err != nil {
				return fmt.Errorf("%w: %w", wellknown.ErrBadDbConn, err)
			}
			t.AppendRow(table.Row{"actors", actors.Count, actors.Newest.Time.Format(time.DateTime), actors.Oldest.Time.Format(time.DateTime)})

			addresses, err := q.GetAddressSummary(ctx)
			if err != nil {
				return fmt.Errorf("%w: %w", wellknown.ErrBadDbConn, err)
			}
			t.AppendRow(table.Row{"addresses", addresses.Count, addresses.Newest.Time.Format(time.DateTime), addresses.Oldest.Time.Format(time.DateTime)})

			categories, err := q.GetCategorySummary(ctx)
			if err != nil {
				return fmt.Errorf("%w: %w", wellknown.ErrBadDbConn, err)
			}
			t.AppendRow(table.Row{"categories", categories.Count, categories.Newest.Time.Format(time.DateTime), categories.Oldest.Time.Format(time.DateTime)})

			customers, err := q.GetCustomersSummary(ctx)
			if err != nil {
				return fmt.Errorf("%w: %w", wellknown.ErrBadDbConn, err)
			}
			t.AppendRow(table.Row{"customers", customers.Count, customers.Newest.Time.Format(time.DateTime), customers.Oldest.Time.Format(time.DateTime)})

			films, err := q.GetFilmsSummary(ctx)
			if err != nil {
				return fmt.Errorf("%w: %w", wellknown.ErrBadDbConn, err)
			}
			t.AppendRow(table.Row{"films", films.Count, films.Newest.Time.Format(time.DateTime), films.Oldest.Time.Format(time.DateTime)})

			payments, err := q.GetPaymentsSummary(ctx)
			if err != nil {
				return fmt.Errorf("%w: %w", wellknown.ErrBadDbConn, err)
			}
			t.AppendRow(table.Row{"payments", payments.Count, payments.Newest.Time.Format(time.DateTime), payments.Oldest.Time.Format(time.DateTime)})

			staff, err := q.GetStaffSummary(ctx)
			if err != nil {
				return fmt.Errorf("%w: %w", wellknown.ErrBadDbConn, err)
			}
			t.AppendRow(table.Row{"staff", staff.Count, staff.Newest.Time.Format(time.DateTime), staff.Oldest.Time.Format(time.DateTime)})

			stores, err := q.GetStoresSummary(ctx)
			if err != nil {
				return fmt.Errorf("%w: %w", wellknown.ErrBadDbConn, err)
			}
			t.AppendRow(table.Row{"stores", stores.Count, stores.Newest.Time.Format(time.DateTime), stores.Oldest.Time.Format(time.DateTime)})

			fmt.Println(t.Render())

			return nil
		},
	}
)
