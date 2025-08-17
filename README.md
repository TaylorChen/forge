## Forge: A Lightweight Go Application Framework

Forge is a lightweight, batteries-included Go framework that provides an HTTP engine abstraction (native implementation; applications depend only on `httpx`), a simple DI container, a pluggable architecture, and a DDD-friendly project structure. It includes first-class support for HTTP, ORM (GORM), Redis, configuration, logging, metrics, health checks, and pluggable service discovery. Licensed under MIT.

### Feature Overview
- HTTP services: route groups, middleware chain, CORS, graceful shutdown, unified error envelope
- Data layer: GORM integration (multiple drivers), Redis client
- Configuration: Viper (multi-env, multi-source, extensible hot reloading)
- Logging: Zap (structured logging)
- Observability and health: Prometheus `/metrics`, `/healthz`
- Swagger: `/swagger` (file mode or swaggo mode)
- gRPC: built-in health and reflection; optional gateway generation
- Developer experience: `forge` scaffolding for DDD projects; Docker/K8s templates

### Quick Start (Step-by-step)
1) Install CLI
```bash
go env -w GOPROXY=https://goproxy.cn,direct # optional
go install github.com/TaylorChen/forge/cmd/forge@latest
```

2) Create a new project
```bash
forge new myapp --module github.com/you/myapp --with-db --with-redis
```

3) Enter the project and run
```bash
cd myapp
go mod tidy
go run ./cmd/server
```

4) Endpoints
- Health: `GET /healthz`
- Metrics: `GET /metrics`
- Swagger: `GET /swagger`

### Optional: Swagger Modes
- File mode (default):
  - The sample `configs/openapi.json` is generated and auto-loaded by `GET /swagger`
  - Disable in production via `swagger.enabled=false`
- Swaggo mode (annotation-based):
  - Add dependencies:
    ```bash
    go get github.com/swaggo/http-swagger github.com/swaggo/files
    ```
  - Mount in code:
    ```go
    // h := httpSwagger.Handler(httpSwagger.URL("/swagger/doc.json"))
    // swagger.MountSwaggo(app.Server.Router(), h)
    ```
  - Configuration:
    ```yaml
    swagger:
      enabled: true
      provider: swaggo
    ```

### Service Discovery (Consul)
```yaml
registry:
  type: consul
  address: "127.0.0.1:8500"
```

### Middleware (JWT & Rate Limit)
```go
r := application.Server.Router()
r.Use(httpx.JWTAuthMiddleware("your-hmac-secret"))
r.Use(httpx.RateLimitMiddleware(httpx.RateLimitOptions{RequestsPerSecond: 20, Burst: 40, KeyByIP: true}))
```

### Code Generation (forge gen -h)
```
Subcommands:
  dao         Generate entity/dao from database schema
  service     Generate service skeleton for a model
  ctrl        Generate REST controller for a model
  enums       Generate enums go file from const blocks
  pb          Compile proto files (requires protoc)
  pbentity    Generate proto messages from database tables
  gateway     Generate HTTP<->gRPC gateway main.go with policies

Usage:
  forge gen dao --driver <sqlite|mysql> --dsn <dsn> --table <name> [--out <dir>] [--model-out <dir>]
  forge gen service --model <Name> [--dao-pkg <import>] [--out <dir>]
  forge gen ctrl --name <name> --model <Name> [--service-pkg <import>] [--api-pkg <import>] [--out <dir>]
  forge gen enums --src <file|dir> --out <dir> --name <enums> [--pkg <pkg>]
  forge gen pb --proto_dir <dir> --go_out <dir> [--with-grpc-gateway]
  forge gen pbentity --driver <sqlite|mysql> --dsn <dsn> --table <name> --out <dir> --pkg <pkg> --proto <file>
  forge gen gateway --out cmd/gateway/main.go [--jwt_secret <secret>] [--rate 20] [--burst 40]
```

### Gateway Policies (JWT / Rate Limiting / Circuit Breaker)
Control via environment variables (no code changes):
- `GATEWAY_ADDR` (default `:8081`)
- `GATEWAY_UPSTREAM` (default `http://localhost:8080`)
- `GATEWAY_JWT_SECRET` (enable HMAC JWT Bearer auth when set)
- `GATEWAY_RATE`, `GATEWAY_BURST` (RPS and burst; `<=0` disables)
- `GATEWAY_CB_ENABLED` (default `true`), `GATEWAY_CB_TIMEOUT_SEC` (default `5`)

Example:
```bash
GATEWAY_JWT_SECRET=dev GATEWAY_RATE=20 GATEWAY_BURST=40 \
GATEWAY_UPSTREAM=http://localhost:8080 \
./gateway
```

### Database Migrations (golang-migrate)
Projects include `migrations/` and Make targets (install CLI first via `brew install golang-migrate` or `go install ...@latest`):
- SQLite:
  ```bash
  make migrate-up MIGRATE_DSN="sqlite3://myapp.db"
  ```
- MySQL:
  ```bash
  make migrate-up MIGRATE_DSN="mysql://root:@tcp(127.0.0.1:3306)/app?multiStatements=true"
  ```

### Local One-Click Dependencies
Each project includes `docker-compose.yml` (mysql/redis/consul/jaeger):
```bash
make dev-up   # start dependencies
make dev-down # stop and clean
```

### DDD Layout (Default)
- `api/`, `internal/controller`, `internal/service`, `internal/dao`, `internal/model`, `internal/boot`

### Telemetry
Optionally enable OpenTelemetry (OTLP):
```yaml
telemetry:
  enabled: true
  endpoint: http://localhost:4318
  sampler_ratio: 1
```

### License
MIT (see `LICENSE`).


