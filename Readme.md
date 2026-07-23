# Go Clean API Boilerplate

A minimal, ready-to-clone starting point for a Go REST API following Clean
Architecture, extracted from [golang-clean-web-api](../Readme.md) (MIT
licensed) with every domain-specific entity (cars, properties, countries...)
stripped out. What's left is the reusable skeleton: generic CRUD plumbing,
JWT + OTP authentication, file upload, structured logging, metrics and the
full observability/docker stack.

## What's included

- **Gin** web framework, versioned routes (`/api/v1`, `/api/v2`)
- **JWT** access/refresh token authentication + role based authorization
- **OTP** login flow (Redis backed) alongside classic username/password login
- **GORM + Postgres**, with soft delete and `CreatedBy/ModifiedBy/DeletedBy`
  audit columns handled automatically via GORM hooks
- A **generic repository/usecase/handler** stack (Go generics) that gives you
  Create/Update/Delete/GetById/GetByFilter (with dynamic filter + pagination)
  for a new entity by writing only its model, DTOs and mapping functions
- **File upload** endpoint (`/api/v1/files`) as a ready-made example of a
  slightly customized handler built on the generic stack
- **Item** (`/api/v1/items`) as the minimal example entity: copy its 6 files
  (model, api/dto, usecase/dto, repository interface, usecase, handler,
  router) to add a new resource
- **Swagger** docs (swaggo), **Prometheus + Grafana** metrics, **ELK** log
  shipping, **Redis** cache, all wired in `docker/docker-compose.yml`

## Project layout

```
src/
├── cmd/                 API, migration and seed entrypoints
├── api/
│   ├── handler/          HTTP handlers + base_generic_crud.go (generic CRUD funcs)
│   ├── router/            route registration per group
│   ├── middleware/         auth (JWT), cors, rate limit, structured logger, recovery, prometheus
│   ├── dto/                 HTTP request/response DTOs + mappers
│   ├── helper/                standard response envelope + error->HTTP status mapping
│   └── validation/             custom validators (phone, password)
├── domain/               framework-free core
│   ├── model/              GORM entities (BaseModel = soft delete + audit)
│   ├── repository/          repository interfaces incl. generic BaseRepository[T]
│   └── filter/               pagination + dynamic filter/sort
├── usecase/              business logic, generic BaseUsecase[TEntity,TCreate,TUpdate,TResponse]
│   └── dto/                usecase-level DTOs
├── infra/                concrete implementations
│   ├── persistence/database/  Postgres connection + dynamic query builder + preload
│   ├── persistence/repository/ BaseRepository[T] implementation + user repository
│   ├── persistence/migration/ versioned SQL migrations embedded in the migrate binary
│   ├── persistence/seed/       idempotent, non-sensitive seed data
│   └── cache/                  Redis
├── dependency/            manual DI: factory functions wiring repositories (with their preloads)
├── config/                Viper config, one yml per environment
├── pkg/                   logging (zap/zerolog), metrics (Prometheus), rate limiter, service errors
├── common/                generic mapper (TypeConverter), string/password/otp helpers
└── docs/                  swagger output (regenerate with `swag init`, see below)
docker/                   Redis, ELK, Prometheus + Grafana
```

## Adding a new CRUD resource

Using `Item` as the template, duplicate:

1. `domain/model/item.go` — the GORM entity
2. `usecase/dto/base.go` — the `CreateX`/`UpdateX`/`X` usecase-level DTOs
3. `domain/repository/repository.go` — the `XRepository` interface (embeds `BaseRepository[model.X]`)
4. `usecase/item_usecase.go` — thin wrapper instantiating `BaseUsecase[...]`
5. `api/dto/item.go` — HTTP request/response DTOs + mapper functions
6. `api/handler/item.go` — calls the generic `Create/Update/Delete/GetById/GetByFilter` handler funcs
7. `api/router/basic.go` — route group registration
8. `dependency/dependency.go` — `GetXRepository` factory
9. `api/api.go` — mount the new router group in `RegisterRoutes`
10. `infra/persistence/migration/` — add a new pair of versioned `up.sql` and
    `down.sql` files for the table

No repository/usecase/handler boilerplate needs to be re-implemented — only
the mapping functions and the wiring above.

## Renaming the module

The module is named `go-clean-api-boilerplate`. To rename it:

```bash
cd src
grep -rl 'go-clean-api-boilerplate' --include='*.go' . | xargs sed -i 's#go-clean-api-boilerplate#github.com/yourorg/yourapp#g'
go mod edit -module github.com/yourorg/yourapp
go mod tidy
```

## Running locally

```bash
docker compose -f "docker/docker-compose.yml" up -d postgres redis setup elasticsearch kibana filebeat prometheus node-exporter alertmanager grafana

cd src
go run ./cmd/migrate up
# Optional development data; this does not create an administrator:
go run ./cmd/seed

go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/main.go --parseDependency --parseInternal
go run ./cmd
```

API available at [http://localhost:5005](http://localhost:5005), Swagger UI
at `/swagger/index.html`.

## Database migrations

Schema changes are managed by
[`golang-migrate`](https://github.com/golang-migrate/migrate) and are not
executed by the API process. Run commands from `src/`:

```bash
# Apply all pending migrations
go run ./cmd/migrate up

# Apply only the next migration
go run ./cmd/migrate up 1

# Roll back one migration (or a specified number)
go run ./cmd/migrate down
go run ./cmd/migrate down 2

# Inspect the current version
go run ./cmd/migrate version
```

Create each schema change as a matching pair in
`src/infra/persistence/migration/`, for example
`000002_add_item_category.up.sql` and
`000002_add_item_category.down.sql`.

`go run ./cmd/seed` is a separate, idempotent operation for optional
non-sensitive data. It does not create an administrator or store a default
password. Provision privileged users through an explicit, environment-specific
administrative process.

## Running everything on Docker

```bash
docker compose -f "docker/docker-compose.yml" up -d --build
```

Compose runs the `migrate` service once, waits for it to finish successfully,
and only then starts the API. The API never runs migrations itself, so scaling
the API does not cause concurrent migration attempts. The optional seed can be
run explicitly with:

```bash
docker compose -f "docker/docker-compose.yml" --profile tools run --rm seed
```

- API: [http://localhost:9000](http://localhost:9000)
- Kibana: [http://localhost:5601](http://localhost:5601) (`elastic` / `@aA123456`)
- Prometheus: [http://localhost:9090](http://localhost:9090)
- Grafana: [http://localhost:3000](http://localhost:3000) (`admin` / `foobar`)

## License

MIT — see [LICENSE](LICENSE). Derived from
[naeemaei/golang-clean-web-api](https://github.com/naeemaei/golang-clean-web-api).
