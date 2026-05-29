# PRP CI Explorer

Local CI test analytics for one repository at a time.

## Development

Generate mock parquet files:

```bash
go run ./cmd/mockdata -out devdata/mock
```

Run backend:

```bash
go run ./cmd/ci-explorer
```

Run frontend:

```bash
cd web
npm install
npm run dev
```

Backend defaults:

- `CI_EXPLORER_DATA_DIR=devdata/mock`
- `CI_EXPLORER_ADDR=:8080`
- `CI_EXPLORER_DEFAULT_BRANCH=main`

Frontend default:

- `NEXT_PUBLIC_API_BASE=http://localhost:8080`

The parquet data contract is documented in `docs/superpowers/specs/2026-05-29-ci-test-explorer-design.md`.
