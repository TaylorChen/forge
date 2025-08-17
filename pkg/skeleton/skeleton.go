package skeleton

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Options struct {
	AppName     string
	ModulePath  string
	WithDB      bool
	WithRedis   bool
	WithDocker  bool
	WithK8s     bool
	ReplacePath string
}

func Generate(opt Options) error {
	root := opt.AppName
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}

	files := map[string]string{
		filepath.Join(root, "go.mod"):                goMod(opt),
		filepath.Join(root, "cmd/server/main.go"):    mainServer(opt),
		filepath.Join(root, "cmd/rpcserver/main.go"): mainRPC(opt),
		filepath.Join(root, "cmd/gateway/main.go"):   mainGateway(opt),
		filepath.Join(root, "configs/config.yaml"):   defaultConfig(),
		filepath.Join(root, "internal/boot/boot.go"): bootInit(opt),
		// DDD files
		filepath.Join(root, "api/user/v1/user.go"):                    apiUserV1(opt),
		filepath.Join(root, "internal/model/entity/user.go"):          modelEntityUser(opt),
		filepath.Join(root, "internal/model/do/user.go"):              modelDoUser(opt),
		filepath.Join(root, "internal/dao/user_dao.go"):               daoUser(opt),
		filepath.Join(root, "internal/service/user/service.go"):       serviceUser(opt),
		filepath.Join(root, "internal/controller/resp/resp.go"):       controllerResp(opt),
		filepath.Join(root, "internal/controller/user/controller.go"): controllerUser(opt),
		filepath.Join(root, "Makefile"):                               projectMakefile(),
		// swagger minimal openapi
		filepath.Join(root, "configs/openapi.json"): openapiJSON(opt),
		// docker-compose
		filepath.Join(root, "docker-compose.yml"): composeYML(),
		// migrations
		filepath.Join(root, "migrations/0001_init.up.sql"):   migrationUp(),
		filepath.Join(root, "migrations/0001_init.down.sql"): migrationDown(),
		// project readme
		filepath.Join(root, "README.md"): projectREADME(opt),
	}

	for p, c := range files {
		if err := ensureDir(filepath.Dir(p)); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(c), 0o644); err != nil {
			return err
		}
	}
	// Ensure additional directories
	extraDirs := []string{
		filepath.Join(root, "manifest", "config"),
		filepath.Join(root, "manifest", "deploy"),
		filepath.Join(root, "manifest", "docker"),
		filepath.Join(root, "resource"),
		filepath.Join(root, "utility"),
	}
	for _, d := range extraDirs {
		if err := ensureDir(d); err != nil {
			return err
		}
	}
	if opt.WithDocker {
		if err := os.WriteFile(filepath.Join(root, "Dockerfile"), []byte(dockerfile()), 0o644); err != nil {
			return err
		}
		if err := ensureDir(filepath.Join(root, ".docker")); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, ".docker", "entrypoint.sh"), []byte(entrypointSh()), 0o755); err != nil {
			return err
		}
	}
	if opt.WithK8s {
		if err := ensureDir(filepath.Join(root, "deploy", "k8s")); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, "deploy", "k8s", "deployment.yaml"), []byte(k8sDeployment(opt.AppName)), 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, "deploy", "k8s", "service.yaml"), []byte(k8sService(opt.AppName)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func ensureDir(dir string) error { return os.MkdirAll(dir, 0o755) }

func mainServer(opt Options) string {
	imports := []string{
		"fmt",
		"github.com/TaylorChen/forge/pkg/app",
		"github.com/TaylorChen/forge/pkg/config",
		fmt.Sprintf("%s/internal/boot", opt.ModulePath),
	}
	return fmt.Sprintf(`package main

import (
%s)

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil { panic(err) }
	application, err := app.New(cfg)
	if err != nil { panic(err) }
	if err := boot.Init(application); err != nil { panic(err) }
	fmt.Println("starting", cfg.AppName, "on", cfg.HTTP.Addr)
	if err := application.Run(); err != nil { panic(err) }
}
`, wrapImports(imports))
}

func mainRPC(opt Options) string {
	return `package main

import (
	"context"
	"fmt"
	"github.com/TaylorChen/forge/pkg/app"
	"github.com/TaylorChen/forge/pkg/config"
	"github.com/TaylorChen/forge/pkg/grpcx"
)

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil { panic(err) }
	application, err := app.New(cfg)
	if err != nil { panic(err) }
	grpcSrv, err := grpcx.New(cfg)
	if err != nil { panic(err) }
	fmt.Println("gRPC server on", cfg.GRPC.Addr)
	if err := grpcSrv.Serve(); err != nil { panic(err) }
	_ = application // reserved for DI reuse if needed
	_ = context.Background()
}
`
}

func mainGateway(opt Options) string {
	imports := []string{
		"log",
		"net/http",
		"net/http/httputil",
		"net/url",
		"sync/atomic",
		"github.com/TaylorChen/forge/pkg/config",
		"github.com/TaylorChen/forge/pkg/registry/consul",
	}
	tmpl := `package main

import (
__IMPORTS__)

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil { panic(err) }
	disc, err := consul.NewDiscovery(cfg.Registry.Address)
	if err != nil { panic(err) }
	var (
		index int64
	)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
		eps, err := disc.List(cfg.AppName)
		if err != nil || len(eps) == 0 {
			w.WriteHeader(http.StatusBadGateway); w.Write([]byte("no backend")); return
		}
		i := int(atomic.AddInt64(&index, 1))
		target := eps[i%len(eps)]
		u, _ := url.Parse("http://"+target)
		proxy := httputil.NewSingleHostReverseProxy(u)
		proxy.Transport = &http.Transport{MaxIdleConnsPerHost: 100}
		proxy.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, e error){
			log.Printf("proxy error: %v", e); rw.WriteHeader(http.StatusBadGateway)
		}
		proxy.ServeHTTP(w, r)
	})
	log.Printf("Gateway on :8081 -> service %s", cfg.AppName)
	_ = http.ListenAndServe(":8081", nil)
}
`
	return withImports(tmpl, imports)
}

func wrapImports(imps []string) string {
	var b strings.Builder
	for _, s := range imps {
		b.WriteString("\t\"")
		b.WriteString(s)
		b.WriteString("\"\n")
	}
	return b.String()
}

func withImports(t string, imports []string) string {
	return strings.Replace(t, "__IMPORTS__", wrapImports(imports), 1)
}

func defaultConfig() string {
	return `app_name: myapp
env: dev
http:
  addr: ":8080"
  read_timeout_sec: 15
  write_timeout_sec: 15
grpc:
  addr: ":9090"
database:
  driver: "sqlite"
  dsn: "file:myapp.db?_foreign_keys=on"
redis:
  addr: ""
  password: ""
  db: 0
metrics:
  enabled: true
  path: "/metrics"
registry:
  type: noop
  address: "127.0.0.1:8500"
swagger:
  enabled: true
  provider: file # file|swaggo
  doc: "configs/openapi.json"
`
}

func projectREADME(opt Options) string {
	return fmt.Sprintf(`# %s

Welcome to %s, generated by Forge.

## Run

- Server: 
  - go run ./cmd/server
- gRPC Server:
  - go run ./cmd/rpcserver
- Gateway (optional):
  - go run ./cmd/gateway

## Endpoints
- Health: GET /healthz
- Metrics: GET /metrics
- Swagger: GET /swagger
`, opt.AppName, opt.AppName)
}

func bootInit(opt Options) string {
	return fmt.Sprintf(`package boot

import (
	"github.com/TaylorChen/forge/pkg/app"
	userctrl "%s/internal/controller/user"
	"%s/internal/dao"
	entity "%s/internal/model/entity"
	usersvc "%s/internal/service/user"
	"github.com/TaylorChen/forge/pkg/swagger"
	"github.com/TaylorChen/forge/pkg/httpx"
	"gorm.io/gorm"
	"os"
	bf "github.com/russross/blackfriday/v2"
)

func Init(a *app.Application) error {
	// swagger at /swagger (doc at /swagger/doc.json)
	swagger.MountFile(a.Server.Router(), "configs/openapi.json")

	// index route: render README.md (Markdown -> HTML)
	r := a.Server.Router()
	r.GET("/", func(c *httpx.Context) {
		b, err := os.ReadFile("README.md")
		if err != nil {
			c.JSON(200, map[string]any{"code": 200, "message": "success"})
			return
		}
		htmlBody := bf.Run(b)
		page := "<!doctype html><html><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"><title>README</title><style>body{font-family:-apple-system,BlinkMacSystemFont,Segoe UI,Roboto,Helvetica,Arial,sans-serif;padding:24px;line-height:1.6;color:#222}pre,code{background:#f6f8fa;border-radius:6px}pre{padding:12px;overflow:auto}code{padding:2px 4px}h1,h2,h3{margin-top:1.2em;border-bottom:1px solid #eee;padding-bottom:.3em}a{color:#0366d6;text-decoration:none}a:hover{text-decoration:underline}table{border-collapse:collapse}td,th{border:1px solid #e1e4e8;padding:6px 12px}</style></head><body>" + string(htmlBody) + "</body></html>"
		c.ResponseWriter().Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = c.ResponseWriter().Write([]byte(page))
	})

	if dbAny, ok := a.DI.Get("gorm"); ok {
		if db, ok2 := dbAny.(*gorm.DB); ok2 {
			_ = db.AutoMigrate(&entity.User{})
			d := dao.NewUserDAO(db)
			s := usersvc.NewService(d)
			userctrl.RegisterHTTP(a.Server.Router(), s)
		}
	}
	return nil
}
`, opt.ModulePath, opt.ModulePath, opt.ModulePath, opt.ModulePath)
}

func apiUserV1(opt Options) string {
	return `package v1

// DTOs for user API

type CreateUserReq struct {
	Name  string ` + "`json:\"name\" binding:\"required\"`" + `
	Email string ` + "`json:\"email\" binding:\"required,email\"`" + `
}

type UserInfo struct {
	ID    uint   ` + "`json:\"id\"`" + `
	Name  string ` + "`json:\"name\"`" + `
	Email string ` + "`json:\"email\"`" + `
}
`
}

func modelEntityUser(opt Options) string {
	return `package entity

type User struct {
	ID    uint   ` + "`gorm:\"primaryKey\" json:\"id\"`" + `
	Name  string ` + "`gorm:\"size:64;not null\" json:\"name\"`" + `
	Email string ` + "`gorm:\"size:128;uniqueIndex\" json:\"email\"`" + `
}
`
}

func modelDoUser(opt Options) string {
	return `package do

// UserQuery defines simple query parameters for listing users.
type UserQuery struct {
	Offset int
	Limit  int
}
`
}

func daoUser(opt Options) string {
	return fmt.Sprintf(`package dao

import (
	"context"
	"%s/internal/model/entity"
	"gorm.io/gorm"
)

type UserDAO struct{ db *gorm.DB }

func NewUserDAO(db *gorm.DB) *UserDAO { return &UserDAO{db: db} }

func (d *UserDAO) Create(ctx context.Context, u *entity.User) error { return d.db.WithContext(ctx).Create(u).Error }

func (d *UserDAO) GetByID(ctx context.Context, id uint) (*entity.User, error) {
	var u entity.User
	if err := d.db.WithContext(ctx).First(&u, id).Error; err != nil { return nil, err }
	return &u, nil
}

func (d *UserDAO) Update(ctx context.Context, u *entity.User) error { return d.db.WithContext(ctx).Save(u).Error }

func (d *UserDAO) Delete(ctx context.Context, id uint) error { return d.db.WithContext(ctx).Delete(&entity.User{}, id).Error }

func (d *UserDAO) List(ctx context.Context, offset, limit int) ([]*entity.User, int64, error) {
	var (
		items []*entity.User
		count int64
	)
	tx := d.db.WithContext(ctx).Model(&entity.User{})
	tx.Count(&count)
	if err := tx.Offset(offset).Limit(limit).Find(&items).Error; err != nil { return nil, 0, err }
	return items, count, nil
}
`, opt.ModulePath)
}

func serviceUser(opt Options) string {
	return fmt.Sprintf(`package user

import (
	"context"
	"%s/internal/dao"
	"%s/internal/model/entity"
)

type Service struct { dao *dao.UserDAO }

func NewService(d *dao.UserDAO) *Service { return &Service{dao: d} }

func (s *Service) Create(u *entity.User) error { return s.dao.Create(context.Background(), u) }

func (s *Service) GetByID(id uint) (*entity.User, error) { return s.dao.GetByID(context.Background(), id) }

func (s *Service) Update(u *entity.User) error { return s.dao.Update(context.Background(), u) }

func (s *Service) Delete(id uint) error { return s.dao.Delete(context.Background(), id) }

func (s *Service) List(offset, limit int) ([]*entity.User, int64, error) { return s.dao.List(context.Background(), offset, limit) }
`, opt.ModulePath, opt.ModulePath)
}

func controllerResp(opt Options) string {
	return `package resp

import "github.com/TaylorChen/forge/pkg/httpx"

type Response[T any] struct {
	Code int    ` + "`json:\"code\"`" + `
	Msg  string ` + "`json:\"msg\"`" + `
	Data T      ` + "`json:\"data,omitempty\"`" + `
}

func OK[T any](c *httpx.Context, data T) {
	c.JSON(200, Response[T]{Code: 0, Msg: "OK", Data: data})
}

func Error(c *httpx.Context, code int, msg string) {
	if code == 0 { code = 1 }
	c.JSON(200, Response[any]{Code: code, Msg: msg})
}
`
}

func controllerUser(opt Options) string {
	return fmt.Sprintf(`package user

import (
	"strconv"
	entity "%s/internal/model/entity"
	usersvc "%s/internal/service/user"
	"github.com/TaylorChen/forge/pkg/httpx"
)

func RegisterHTTP(r httpx.Router, s *usersvc.Service) {
	g := r.Group("/api/v1/user")
	g.POST("", func(c *httpx.Context){
		var m entity.User
		if err := c.ShouldBindJSON(&m); err != nil { c.JSON(200, map[string]any{"code":400,"message": err.Error()}); return }
		if err := s.Create(&m); err != nil { c.JSON(200, map[string]any{"code":500,"message": err.Error()}); return }
		c.JSON(200, map[string]any{"code":200,"message":"success","data": m})
	})
	g.GET(":id", func(c *httpx.Context) {
		id64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
		m, err := s.GetByID(uint(id64))
		if err != nil { c.JSON(200, map[string]any{"code":404,"message": err.Error()}); return }
		c.JSON(200, map[string]any{"code":200,"message":"success","data": m})
	})
	g.PUT(":id", func(c *httpx.Context){
		var m entity.User
		if err := c.ShouldBindJSON(&m); err != nil { c.JSON(200, map[string]any{"code":400,"message": err.Error()}); return }
		if err := s.Update(&m); err != nil { c.JSON(200, map[string]any{"code":500,"message": err.Error()}); return }
		c.JSON(200, map[string]any{"code":200,"message":"success"})
	})
	g.DELETE(":id", func(c *httpx.Context){
		id64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
		if err := s.Delete(uint(id64)); err != nil { c.JSON(200, map[string]any{"code":500,"message": err.Error()}); return }
		c.JSON(200, map[string]any{"code":200,"message":"success"})
	})
	g.GET("", func(c *httpx.Context){
		items, total, err := s.List(0, 20)
		if err != nil { c.JSON(200, map[string]any{"code":500,"message": err.Error()}); return }
		c.JSON(200, map[string]any{"code":200,"message":"success","data": map[string]any{"total": total, "items": items}})
	})
}
`, opt.ModulePath, opt.ModulePath)
}

func goMod(opt Options) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("module %s\n\ngo 1.22\n\nrequire (\n\tgithub.com/TaylorChen/forge v0.0.0\n\tgorm.io/gorm v1.25.10\n)\n", opt.ModulePath))
	if strings.TrimSpace(opt.ReplacePath) != "" {
		b.WriteString("\nreplace github.com/TaylorChen/forge => ")
		b.WriteString(strings.TrimSpace(opt.ReplacePath))
		b.WriteString("\n")
	}
	return b.String()
}

func dockerfile() string {
	return `# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod tidy && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/app ./cmd/server

FROM gcr.io/distroless/base-debian11
WORKDIR /
COPY --from=builder /out/app /app
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/app"]
`
}

func entrypointSh() string {
	return `#!/bin/sh
set -euo pipefail
exec /app "$@"
`
}

func k8sDeployment(name string) string {
	return fmt.Sprintf(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: %s
spec:
  replicas: 1
  selector:
    matchLabels:
      app: %s
  template:
    metadata:
      labels:
        app: %s
    spec:
      containers:
        - name: %s
          image: %s:latest
          imagePullPolicy: IfNotPresent
          ports:
            - containerPort: 8080
          env:
            - name: FORGE_ENV
              value: "prod"
`, name, name, name, name, name)
}

func k8sService(name string) string {
	return fmt.Sprintf(`apiVersion: v1
kind: Service
metadata:
  name: %s
spec:
  type: ClusterIP
  selector:
    app: %s
  ports:
    - name: http
      port: 80
      targetPort: 8080
`, name, name)
}

func openapiJSON(opt Options) string {
	return fmt.Sprintf(`{
  "openapi": "3.0.0",
  "info": { "title": "%s API", "version": "0.1.0" },
  "paths": {
    "/healthz": {"get": {"summary": "Healthz", "responses": {"200": {"description": "OK"}}}},
    "/api/v1/user": {"post": {"summary": "Create user", "responses": {"200": {"description": "OK"}}}},
    "/api/v1/user/{id}": {
      "get": {"summary": "Get user", "parameters": [{"name":"id","in":"path","required":true,"schema":{"type":"integer"}}], "responses": {"200": {"description": "OK"}}},
      "put": {"summary": "Update user", "parameters": [{"name":"id","in":"path","required":true,"schema":{"type":"integer"}}], "responses": {"200": {"description": "OK"}}},
      "delete": {"summary": "Delete user", "parameters": [{"name":"id","in":"path","required":true,"schema":{"type":"integer"}}], "responses": {"200": {"description": "OK"}}}
    }
  }
}
`, opt.AppName)
}

func migrationUp() string {
	return `-- example migration
CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  email TEXT UNIQUE
);
`
}

func migrationDown() string {
	return `DROP TABLE IF EXISTS users;`
}

func composeYML() string {
	return `version: "3.9"
services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ALLOW_EMPTY_PASSWORD: "yes"
      MYSQL_DATABASE: app
    ports:
      - "3306:3306"
  redis:
    image: redis:7
    ports:
      - "6379:6379"
  consul:
    image: consul:1.15
    command: agent -dev -client=0.0.0.0
    ports:
      - "8500:8500"
  jaeger:
    image: jaegertracing/all-in-one:1.57
    ports:
      - "16686:16686"
      - "4318:4318"
`
}

func projectMakefile() string {
	return `SHELL := /bin/bash

APP ?= myapp

.PHONY: run
run:
	go run ./cmd/server

.PHONY: swag
swag:
	@echo "Install swag CLI if missing: go install github.com/swaggo/swag/cmd/swag@latest"
	@which swag >/dev/null 2>&1 || (echo "swag not found, install with: go install github.com/swaggo/swag/cmd/swag@latest" && exit 1)
	@swag init -g ./cmd/server/main.go -o ./docs

.PHONY: deps-swaggo
deps-swaggo:
	go get github.com/swaggo/http-swagger github.com/swaggo/files

.PHONY: build
build:
	go build ./...

.PHONY: dev-up
dev-up:
	docker compose up -d

.PHONY: dev-down
dev-down:
	docker compose down -v

# Database migrations using golang-migrate CLI
# Usage example (SQLite): make migrate-up MIGRATE_DSN="sqlite3://myapp.db"
# Usage example (MySQL):  make migrate-up MIGRATE_DSN="mysql://root:@tcp(127.0.0.1:3306)/app?multiStatements=true"
MIGRATE_DSN ?=

.PHONY: migrate-up
migrate-up:
	@which migrate >/dev/null 2>&1 || (echo "Install migrate: brew install golang-migrate || go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest" && exit 1)
	migrate -path ./migrations -database "$(MIGRATE_DSN)" up

.PHONY: migrate-down
migrate-down:
	@which migrate >/dev/null 2>&1 || (echo "Install migrate: brew install golang-migrate || go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest" && exit 1)
	migrate -path ./migrations -database "$(MIGRATE_DSN)" down 1
`
}
