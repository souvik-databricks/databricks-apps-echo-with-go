# Echo (Go) on Databricks Apps

A sample [Echo](https://echo.labstack.com/) web app written in **Go** that runs natively on [Databricks Apps](https://docs.databricks.com/en/apps/index.html) — deployed via DABs (Databricks Asset Bundles).

## What's the approach?

Databricks Apps instances are shipped with **Python and `uv`**, but no preinstalled Go toolchain.

This project uses a lightweight Python launcher that bootstraps a Go toolchain at startup using [micromamba](https://mamba.readthedocs.io/en/latest/user_guide/micromamba.html), builds the Echo binary, and hands off execution to it.

## How it works

```
Databricks App Instance
=========================

uv run scripts/launcher.py
  |-- 1. Downloads micromamba
  |-- 2. Creates conda env from environment.yml (go=1.25)
  |-- 3. go mod download && go build -o /tmp/app/main .
  '-- 4. exec /tmp/app/main

main.go  -->  serves on $DATABRICKS_APP_PORT
```

The Echo handler queries **Databricks SQL** using the forwarded user token (`X-Forwarded-Access-Token` request header), so each user sees data scoped to their own permissions.

## Project structure

```
.
├── main.go                # Echo app (handler + render + SQL client)
├── go.mod                 # Module + Echo v4 dep
├── scripts/
│   └── launcher.py        # Python bootstrap
├── environment.yml        # conda env: go=1.25
└── databricks.yml         # DABs bundle definition
```

## Prerequisites

- [Databricks CLI](https://docs.databricks.com/en/dev-tools/cli/install.html) installed and authenticated
- A Databricks SQL Warehouse ID
- Access to a Databricks workspace

## Deploy

```bash
databricks bundle validate
databricks bundle deploy --var "sql_warehouse_id=<YOUR_WAREHOUSE_ID>"
databricks bundle run echo-app-go --var "sql_warehouse_id=<YOUR_WAREHOUSE_ID>"
```

## Configuration

| Setting         | Value                                                     |
| --------------- | --------------------------------------------------------- |
| App name        | `echo-app-go`                                             |
| Start command   | `uv run scripts/launcher.py`                              |
| User API scopes | `sql`                                                     |
| Variable        | `sql_warehouse_id` — passed as `SQL_WAREHOUSE_ID` env var |

## Cold-start cost

First container start runs micromamba install + Go install + `go build`. Expect ~30–60s on top of normal app startup. Subsequent restarts of the same container reuse `/tmp/mamba/env` and `/tmp/go-cache`; full container restarts pay the full cost.

## Authentication

Databricks Apps handle auth automatically. The handler reads the user's token from the `X-Forwarded-Access-Token` header injected by the Apps proxy — no secrets management needed.

## Adapting this for your own Echo app

1. Replace handlers in `main.go` with your routes
2. Add Go module deps with `go get` (re-run `go mod tidy`)
3. Update the SQL query or data source as needed
4. Re-deploy with `databricks bundle deploy`

## References

- [Databricks Apps](https://docs.databricks.com/en/apps/index.html)
- [Echo](https://echo.labstack.com/)
- [micromamba](https://mamba.readthedocs.io/en/latest/user_guide/micromamba.html)
- [uv](https://docs.astral.sh/uv/)
