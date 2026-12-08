# Gator

Gator is a command-line RSS feed aggregator. It lets multiple users register, follow RSS feeds, periodically scrape new posts from those feeds into a Postgres database, and browse the posts from feeds they follow.

## Prerequisites

- [Go](https://go.dev/dl/) 1.27.4 or later
- [PostgreSQL](https://www.postgresql.org/download/) running locally or reachable over the network
- [goose](https://github.com/pressly/goose) for running database migrations (`go install github.com/pressly/goose/v3/cmd/goose@latest`)

## Quick Start

1. Create a Postgres database for the app, e.g.:
   ```sh
   createdb gator
   ```
2. Create your config file (see [Configuration](#configuration) below) pointing at that database.
3. Run the database migrations:
   ```sh
   goose -dir sql/schema postgres "postgres://<user>:<password>@localhost:5432/gator?sslmode=disable" up
   ```
4. Install the CLI (see [Installing the CLI](#installing-the-cli) below).
5. Register a user and start using the app:
   ```sh
   gator register alice
   gator addfeed "Hacker News" https://news.ycombinator.com/rss
   gator agg 1m
   ```

## Installing the CLI

From the repository root, install the `gator` binary to your `$GOBIN` (or `$GOPATH/bin` if `$GOBIN` isn't set):

```sh
go install .
```

Make sure that directory is on your `$PATH`, then the `gator` command is available anywhere.

Alternatively, run it without installing via:

```sh
go run . <command> [args...]
```

## Configuration

Gator reads its configuration from `~/.gatorconfig.json`. This file must exist before you run any command — create it manually:

```json
{
  "db_url": "postgres://<user>:<password>@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

- `db_url` — Postgres connection string for your `gator` database.
- `current_user_name` — the currently logged-in user. You can leave this blank initially; it's set automatically by `register` and `login`.

## Commands

| Command | Arguments | Login required | Description |
| --- | --- | --- | --- |
| `register` | `<name>` | No | Creates a new user and logs in as them. |
| `login` | `<name>` | No | Switches the current user to an existing user. |
| `reset` | — | No | Deletes all users and feeds from the database. |
| `users` | — | No | Lists all registered users, marking the current one. |
| `addfeed` | `<name> <url>` | Yes | Adds a new RSS feed and automatically follows it. |
| `feeds` | — | No | Lists all feeds known to the app, with their creator. |
| `follow` | `<url>` | Yes | Follows an existing feed by URL. |
| `following` | — | Yes | Lists the feeds the current user follows. |
| `unfollow` | `<url>` | Yes | Unfollows a feed by URL. |
| `agg` | `<interval>` | No | Continuously scrapes the least-recently-fetched feed every `interval` (e.g. `1m`, `30s`), storing new posts. Runs until interrupted. |
| `browse` | `[limit]` | Yes | Shows posts from feeds the current user follows, newest first. Defaults to 2 posts if `limit` is omitted. |

"Login required" commands look up the current user from the config file (`current_user_name`), so make sure you've run `register` or `login` first.
