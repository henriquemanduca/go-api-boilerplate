# Repository Guidelines

## Project Structure & Module Organization

This Go 1.22 API has its module in `src/`; run Go commands there.
`src/cmd/main.go` bootstraps the service. HTTP code is in `src/api/`, core
types and interfaces in `src/domain/`, business logic in `src/usecase/`, and
Postgres implementations in `src/infra/`. Configuration, migrations, and
generated Swagger files live in `src/config/`, `src/infra/persistence/migration/`,
and `src/docs/`. Docker configuration is in `docker/`.

## Build, Test, and Development Commands

- `cd src && go run ./cmd` starts the API locally (with Postgres and Redis
  available).
- `cd src && go build ./...` compiles every package and catches build errors.
- `cd src && go test ./...` runs all Go tests; add tests alongside the package
  they cover.
- `docker compose -f docker/docker-compose.yml up -d --build` starts the full
  containerized stack.
- `cd src && swag init -g cmd/main.go --parseDependency --parseInternal`
  regenerates Swagger files after API annotation changes.

## Coding Style & Naming Conventions

Format Go code with `gofmt -w <files>`. Use tabs and standard Go naming:
exported identifiers use `PascalCase`, private ones `camelCase`, and packages
short lowercase words. Keep HTTP translation in handlers, rules in use cases,
and persistence in repositories. Model CRUD resources after `Item`.

## Testing Guidelines

Use Go's `testing` package, `*_test.go` files, and
`Test<Subject>_<Scenario>` functions. Prefer table-driven validation, mapping,
and use-case tests. No coverage threshold exists; add focused tests where
practical and ensure `go test ./...` passes.

## Commit & Pull Request Guidelines

No local commit convention is established. Use concise imperative subjects,
such as `Add item search filter`, and keep commits focused. Pull requests need
a change summary, validation performed, relevant issues, and request/response
examples or screenshots for API or Swagger changes.

## Docker Services

`docker/docker-compose.yml` starts the stack:

- **Postgres** stores application data; **PgAdmin** (`:8090`) provides a web UI
  for inspecting it.
- **Elasticsearch** indexes logs; **Kibana** (`:5601`) searches and visualizes
  them; **Filebeat** ships application logs to Elasticsearch. **setup** creates
  the required ELK users and roles.
- **Prometheus** (`:9090`) collects API and host metrics; **node-exporter**
  exposes host metrics; **Grafana** (`:3000`) provides preconfigured dashboards;
  **Alertmanager** (`:9093`) receives and routes Prometheus alerts.
- **api** builds and runs the Go service, exposing it on `:9000`.

Use the relevant `src/config/config-*.yml` file. Never commit real credentials,
tokens, or local logs; replace development defaults before deployment.
