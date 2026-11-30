---
Title: Database Access
Created: 2026-11-29T16:10:07-08:00
Updated: 2026-11-29T16:10:07-08:00
Tags:
---

# Database Access

Data access is a critical point of any service. I've already spent too much time agonizing over it, so I'm going to keep this very short:

1. To get to this faster, I'm using [the DVD store sample database from Neon][19082f]. I guess we're making an app for BestBuy?
2. In the interest of having AWS as my target, I'm leveraging a [ministack][0c8522] docker container, and using its RDS target. This spins up a dependent PostgreSQL container in which the data will actually live. It becomes a TODO item for me to switch my datastore from PostgreSQL to RDS proper, if a separate package is necessary to allow the transition.
    1. As an aside, I prefer for an app to have raw database access. In the past I've seen it done that database access is gated by the EC2 host upon which an app container is running. From there, direct access to the DB url is handled properly. It separates the concern of network security from the application and lets Ops and Eng focus on their respective domains.
3. I like using [`sqlc`][67bb28] to bridge the gap between SQL and Go code. Of course it's possible to work without it and just fall back to my own queries and raw `pgx/v5`, but this does the heavy lifting for me and lets me focus on the queries themselves. It also doesn't impose a full ORM. It also also lets me focus on tests that make sure the queries work, rather than have to write tests that test the connection logic. Win, win, win.
4. For now, a db connection pool will be built from a full URL envar and that will become the core of my `sqlc` access. Any time I need something new, the pattern is simple. New `sqlc` query, and a call to `go generate ./datastore/...`. I'll also be emitting a Querier interface for easier testing.

As my first demonstration of working data access, I'll print a table with some summary stats from each entity in the table.

<!-- Links -->

[67bb28]: https://sqlc.dev/
[19082f]: https://neon.com/postgresql/getting-started/sample-database
[0c8522]: https://ministack.org/
