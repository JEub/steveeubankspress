# Steve Eubanks Press

The public author site for Steve Eubanks. It is a small Go server that renders HTML from a SQLite database. There is no JavaScript framework and no Node build.

The 2018 Flask site that used to live in this repository is gone. This version starts from a new Go module. The look follows an editorial layout (masthead, paper background, Bodoni and Source Serif) and the database follows the same tables as that design: users, books, tags, book_tags, press_mentions, plus a `pages` table for About and Contact copy.

James runs it on a DigitalOcean droplet at <https://jseubanks.com>, with Caddy in front for HTTPS. This repository does not configure Caddy, DNS, or the host. See [Later](#later).

## Run locally

Go 1.22 or newer.

```bash
go run ./cmd/site migrate
go run ./cmd/site seed
ADDR=:8080 DB_PATH=data/site.db SITE_URL=http://localhost:8080 go run ./cmd/site
```

Then open <http://localhost:8080>. `serve` (the default when you pass no command) applies migrations before it listens, so the `migrate` step is optional. `seed` does not run on startup. Run it once. Running it again does not duplicate rows or overwrite edits.

```text
site            serve HTTP
site serve      same
site migrate    apply migrations and exit
site seed       migrate, then load the embedded catalog
```

Stop the server with Ctrl-C. It finishes open requests, then exits.

## Environment

| Variable | Default | Purpose |
| --- | --- | --- |
| `ADDR` | `:8080` | Listen address |
| `DB_PATH` | `data/site.db` | SQLite file. Parent directories are created. |
| `SITE_URL` | `https://jseubanks.com` | Absolute origin used for canonical URLs, Open Graph, sitemap, and robots.txt. No trailing slash. |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |

`deploy/site.env.example` is the same list for systemd. Do not commit a real env file.

## Project layout

```text
cmd/site/                  main: serve, migrate, seed, graceful shutdown
internal/config/           reads the four environment variables
internal/store/            SQLite open, goose migrations, seed, catalog reads
internal/store/schema.sql  tables sqlc compiles against
internal/store/migrations/ goose Up/Down (the Up section matches schema.sql)
internal/store/queries/    SQL that sqlc turns into Go
internal/store/seed.sql    catalog copied from the 2018 pages
internal/web/              handlers, templates, CSS, images
sqlc.yaml                  sqlc configuration (generated Go is committed)
deploy/                    example systemd unit and env file
Dockerfile                 single static binary plus a writable data directory
```

Templates and static files are embedded in the binary (`embed.FS`). The droplet needs the `site` binary and a place to put the database. It does not need the source tree at runtime.

Routes:

| Path | Page |
| --- | --- |
| `/` | Home. The hero is the first published book with `is_featured` set, in `sort_order`. |
| `/books` | Catalog. `?tag=` limits the list. Matching ignores case. |
| `/books/{slug}` | One book, buy links, and press mentions linked to that book. Unknown slugs are a 404. |
| `/press` | Every press mention. |
| `/about`, `/contact` | Copy from the `pages` table. |
| `/healthz` | `ok` when the database answers. |
| `/sitemap.xml`, `/robots.txt` | For crawlers. |

A missing path renders the 404 page and returns status 404.

## Database

SQLite is opened with the pure-Go driver `modernc.org/sqlite` (no CGO). Connections use WAL, `foreign_keys=ON`, and a busy timeout. sqlc generates the query methods in `internal/store`. Do not edit `*.sql.go` by hand. After changing `schema.sql` or `queries/`:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.27.0
sqlc generate
```

Keep the `-- +goose Up` section of `internal/store/migrations/00001_schema.sql` identical to `schema.sql`. `TestMigrationMatchesSchema` fails if they drift.

Tables:

- `users` — for a later admin login. This server never creates a user and never checks a password.
- `books` — title, subtitle, slug, description, cover, publisher, publication date, ISBN, page count, store URLs, featured, published, sort order, timestamps.
- `tags` and `book_tags` — many-to-many. The public catalog only shows tags that are attached to a published book.
- `press_mentions` — outlet, headline, optional pull quote and URL, optional book.
- `pages` — editable About and Contact text. The admin screen that writes these rows is a later PR.

Unpublished books (`is_published = 0`) are left out of every public query.

## Seed

`internal/store/seed.sql` is embedded and applied by `site seed`. Titles, descriptions, cover paths, and Amazon links are copied from the old `templates/home.html` and `templates/all_books.html`. Publishers, dates, ISBNs, other store links, prices, and tags were not on those pages, so the seed leaves them empty.

The four titles in the old "Recent Books" section are `is_featured = 1`, in that same order. All American is first, so it is the home hero. Cover images are in `internal/web/static/covers/`. The portrait is the headshot from the old home page.

The About page is the one biography paragraph from that home page, followed by `[About bio — to be provided]`. Contact is `[Contact copy — to be provided]`. The mailto address on the contact page is the one published in the old README (`jseubanks@comcast.net`). Inserts use `ON CONFLICT DO NOTHING`, so a second seed keeps any row you have edited.

## Tests

```bash
go vet ./...
go test ./...
go build ./...
```

GitHub Actions (`.github/workflows/ci.yml`) runs those three.

## Deploy

Build a static binary:

```bash
CGO_ENABLED=0 go build -o site ./cmd/site
```

Or the image:

```bash
docker build -t steveeubankspress .
docker run --rm -p 8080:8080 -v steveeubanks-data:/data -e SITE_URL=https://jseubanks.com steveeubankspress
```

Seed a new volume once, with the same `DB_PATH`:

```bash
docker run --rm -v steveeubanks-data:/data steveeubankspress seed
```

`deploy/site.service` is an example systemd unit. The process listens on `ADDR` and does not terminate TLS itself.

## Later

These are intentionally not in this version:

- **Caddy.** Put it on the droplet in front of `127.0.0.1:8080` so `jseubanks.com` is HTTPS. A sketch, not a config this repo ships:

  ```caddyfile
  jseubanks.com {
      reverse_proxy 127.0.0.1:8080
  }
  ```

- **Backups.** Copy the SQLite file on a schedule. Checkpoint WAL first so the copy is one file, for example `sqlite3 "$DB_PATH" ".backup /var/backups/site.db"`, or stop the service and copy `site.db` together with any `-wal` file. Do not commit the database.

- **Admin UI and login.** The `users` table is ready (email, password hash, active, superuser). There is no `/admin`, no session, and no default password. Tags, press mentions, and page text are read by the public site and written today only by SQL, the seed, or tests.
- **Newsletter.** The footer links to the contact page. It does not collect addresses.

