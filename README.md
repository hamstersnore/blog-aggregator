# gator

`gator` is a small CLI RSS feed aggregator backed by PostgreSQL. It lets you register users, add and follow RSS feeds, fetch posts on a schedule, and browse saved posts from the command line.

## Prerequisites

To run this program, you'll need:

- [Go](https://go.dev/dl/) installed (this module targets Go 1.27+)
- [PostgreSQL](https://www.postgresql.org/download/) installed and running
- [goose](https://github.com/pressly/goose) for running database migrations

Install `goose` with:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

## Install the CLI

Install the CLI with `go install`:

```bash
go install github.com/hamstersnore/blog-aggregator@latest
```

This installs the `blog-aggregator` binary to `$GOBIN` (or `$GOPATH/bin` if `$GOBIN` is not set). Make sure that directory is on your `PATH`.

If you cloned the repository locally, you can also install from the repo root:

```bash
go install .
```

After installing, run commands as:

```bash
blog-aggregator <command> [args...]
```

## Configuration

The program reads its config from `~/.gatorconfig.json`.

Create that file with your database connection string:

```json
{
  "db_url": "postgres://USERNAME:PASSWORD@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

- `db_url` is the PostgreSQL connection string for your database.
- `current_user_name` is managed by the CLI when you register or log in (you can leave it empty initially).

## Database setup

1. Create a PostgreSQL database:

   ```bash
   createdb gator
   ```

2. Run the migrations from the repository root:

   ```bash
   goose -dir sql/schema postgres "postgres://USERNAME:PASSWORD@localhost:5432/gator?sslmode=disable" up
   ```

Use the same connection string in both `~/.gatorconfig.json` and the `goose` command.

## Usage

Run the CLI with:

```bash
blog-aggregator <command> [args...]
```

### Commands

- `register <name>` — create a new user and set it as the current user.
- `login <name>` — set the current user in the config.
- `users` — list all users (marks the current user).
- `addfeed <name> <url>` — add an RSS feed and follow it as the current user.
- `feeds` — list all feeds and who added them.
- `follow <url>` — follow an existing feed by URL.
- `following` — list feeds the current user follows.
- `unfollow <url>` — unfollow a feed by URL.
- `browse [limit]` — show recent saved posts from feeds you follow (default limit: 2).
- `agg <duration>` — continuously fetch feeds on an interval (for example `30s`, `1m`, `5m`).
- `reset` — delete all users (destructive; useful for local development).

### Example

Register a user and add a feed:

```bash
blog-aggregator register alice
blog-aggregator addfeed "Boot.dev Blog" "https://blog.boot.dev/index.xml"
```

Start the aggregator in one terminal (it will keep running and fetch feeds on the interval you set):

```bash
blog-aggregator agg 1m
```

Then browse saved posts in another terminal:

```bash
blog-aggregator browse 5
```
