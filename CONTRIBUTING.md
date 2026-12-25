# Contributing

Bug reports, ideas and pull requests are welcome. For larger changes, please open an issue first.

## Development

You need Go 1.27, Node.js 24 and a PostgreSQL server.

```sh
docker run -d --name vt-db -p 5432:5432 -e POSTGRES_PASSWORD=dev postgres:18-alpine

# Server on port 8080
export DATABASE_URL="postgres://postgres:dev@localhost:5432/postgres?sslmode=disable"
go run ./cmd/verbrauchstracker

# Web interface with live reload on port 5173, in a second terminal
cd web && npm ci && npm run dev
```

`go run` serves the interface from `web/dist`, so run `npm run build` there if you want to use port 8080 directly.

## Checks

```sh
export TEST_DATABASE_URL="$DATABASE_URL"   # tests use their own schemas and remove them
go vet ./... && go test ./...
(cd web && npm run check)
shellcheck deploy/proxmox/*.sh scripts/*.sh
```

Without `TEST_DATABASE_URL`, the API tests are skipped.

## Layout

| Path | Content |
| --- | --- |
| `cmd/verbrauchstracker` | Program start and maintenance commands |
| `internal/server` | HTTP API and its tests, `openapi.yaml` |
| `internal/calc` | Consumption and yearly figures |
| `internal/export` | CSV and PDF |
| `internal/db/migrations` | Database schema, one new file per change |
| `web` | Interface in Svelte and TypeScript, texts in `src/lib/i18n.svelte.ts` |
| `deploy/proxmox` | Installer for Proxmox VE |

After changing dependencies, run `scripts/licenses.sh`. A tag such as `v1.2.3` builds a release, whose notes come from `CHANGELOG.md`.
