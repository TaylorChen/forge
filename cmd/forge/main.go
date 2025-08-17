package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/TaylorChen/forge/pkg/gen/ctrl"
	"github.com/TaylorChen/forge/pkg/gen/dao"
	"github.com/TaylorChen/forge/pkg/gen/enums"
	"github.com/TaylorChen/forge/pkg/gen/gateway"
	"github.com/TaylorChen/forge/pkg/gen/pb"
	"github.com/TaylorChen/forge/pkg/gen/pbentity"
	"github.com/TaylorChen/forge/pkg/gen/service"
	"github.com/TaylorChen/forge/pkg/skeleton"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		usage()
		return
	}

	switch os.Args[1] {
	case "new":
		cmdNew(os.Args[2:])
	case "gen":
		cmdGen(os.Args[2:])
	default:
		usage()
	}
}

func usage() {
	fmt.Println("Forge - Lightweight Go framework CLI")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  forge <command> [options]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  new           Create a new project from skeleton")
	fmt.Println("  gen           Code generators (dao/service/ctrl/enums/pb/pbentity/gateway)")
	fmt.Println()
	fmt.Println("Global Options:")
	fmt.Println("  -h, --help    Show help")
	fmt.Println()
	fmt.Println("Environment:")
	fmt.Println("  FORGE_REPLACE Absolute path to local forge framework (used by 'new' when --replace not set)")
	fmt.Println()
	fmt.Println("Command Details:")
	fmt.Println("  forge new <appname> --module <module_path> [--with-db] [--with-redis] [--with-docker] [--with-k8s] [--replace <path>]")
	fmt.Println("    Examples:")
	fmt.Println("      forge new myapp --module github.com/you/myapp --with-db --with-redis --replace /abs/path/to/forge")
	fmt.Println()
	fmt.Println("  forge gen ...  (see 'forge gen -h' for subcommands)")
}

func genUsage() {
	fmt.Println("forge gen - Code Generators")
	fmt.Println()
	fmt.Println("Subcommands:")
	fmt.Println("  dao           Generate entity/dao from database schema")
	fmt.Println("  service       Generate service skeleton for a model")
	fmt.Println("  ctrl          Generate REST controller for a model")
	fmt.Println("  enums         Generate enums go file from const blocks")
	fmt.Println("  pb            Compile proto files (requires protoc)")
	fmt.Println("  pbentity      Generate proto messages from database tables")
	fmt.Println("  gateway       Generate HTTP<->gRPC gateway main.go with policies")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  forge gen dao --driver <sqlite|mysql> --dsn <dsn> --table <name> [--out <dir>] [--model-out <dir>]")
	fmt.Println("  forge gen service --model <Name> [--dao-pkg <import>] [--out <dir>]")
	fmt.Println("  forge gen ctrl --name <name> --model <Name> [--service-pkg <import>] [--api-pkg <import>] [--out <dir>]")
	fmt.Println("  forge gen enums --src <file_or_dir> --out <dir> --name <enums>")
	fmt.Println("  forge gen pb --proto_dir <dir> --go_out <dir> [--with-grpc-gateway]")
	fmt.Println("  forge gen pbentity --driver <sqlite|mysql> --dsn <dsn> --table <name> --out <dir> --pkg <pkg> --proto <file>")
	fmt.Println("  forge gen gateway --out cmd/gateway/main.go [--jwt_secret <secret>] [--rate 20] [--burst 40]")
	fmt.Println()
}

func cmdNew(args []string) {
	fs := flag.NewFlagSet("new", flag.ExitOnError)
	module := fs.String("module", "", "go module path")
	withDB := fs.Bool("with-db", false, "include GORM setup")
	withRedis := fs.Bool("with-redis", false, "include Redis setup")
	withDocker := fs.Bool("with-docker", true, "include Dockerfile")
	withK8s := fs.Bool("with-k8s", true, "include Kubernetes manifests")
	replacePath := fs.String("replace", "", "replace path for github.com/TaylorChen/forge (absolute path); if empty, uses FORGE_REPLACE env when set")
	_ = fs.Parse(args)

	if fs.NArg() == 0 {
		fmt.Println("missing app name")
		os.Exit(2)
	}
	name := fs.Arg(0)
	if *module == "" {
		*module = filepath.Join("github.com", "example", name)
	}

	if *replacePath == "" {
		if env := os.Getenv("FORGE_REPLACE"); strings.TrimSpace(env) != "" {
			*replacePath = strings.TrimSpace(env)
		}
	}

	opt := skeleton.Options{AppName: name, ModulePath: *module, WithDB: *withDB, WithRedis: *withRedis, WithDocker: *withDocker, WithK8s: *withK8s, ReplacePath: *replacePath}
	if err := skeleton.Generate(opt); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	fmt.Println("Project created at", filepath.Clean(name))
	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("Next steps:\n1) cd", name, "\n2) go mod tidy\n3) go run ./cmd/server")
}

func cmdGen(args []string) {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		genUsage()
		return
	}
	sub := args[0]
	switch sub {
	case "dao":
		fs := flag.NewFlagSet("gen dao", flag.ExitOnError)
		driver := fs.String("driver", "sqlite", "database driver (sqlite|mysql)")
		dsn := fs.String("dsn", "", "database dsn")
		table := fs.String("table", "", "table name")
		outDir := fs.String("out", "", "dao output dir (default internal/dao)")
		modelDir := fs.String("model-out", "", "model(entity) output dir (default internal/model/entity)")
		_ = fs.Parse(args[1:])
		if *table == "" || *dsn == "" {
			fmt.Println("missing --table or --dsn")
			os.Exit(2)
		}
		var err error
		switch *driver {
		case "sqlite":
			err = dao.GenerateSQLite(*dsn, *table, *outDir, *modelDir)
		case "mysql":
			err = dao.GenerateMySQL(*dsn, *table, *outDir, *modelDir)
		default:
			fmt.Println("unsupported driver:", *driver)
			os.Exit(2)
		}
		if err != nil {
			fmt.Println("error:", err)
			os.Exit(1)
		}
		fmt.Println("gen dao done")
	case "service":
		fs := flag.NewFlagSet("gen service", flag.ExitOnError)
		model := fs.String("model", "", "PascalCase model name, e.g., User")
		dapkg := fs.String("dao-pkg", "", "dao import path")
		out := fs.String("out", "", "output dir, default internal/service/<lower>")
		_ = fs.Parse(args[1:])
		if *model == "" {
			fmt.Println("missing --model")
			os.Exit(2)
		}
		if err := service.Generate(*model, *dapkg, *out); err != nil {
			fmt.Println("error:", err)
			os.Exit(1)
		}
		fmt.Println("gen service done")
	case "ctrl":
		fs := flag.NewFlagSet("gen ctrl", flag.ExitOnError)
		name := fs.String("name", "", "route name, e.g., user")
		model := fs.String("model", "", "PascalCase model name, e.g., User")
		spkg := fs.String("service-pkg", "", "service import path")
		apkg := fs.String("api-pkg", "", "api v1 import path")
		out := fs.String("out", "", "output dir, default internal/controller/<name>")
		_ = fs.Parse(args[1:])
		if *name == "" || *model == "" {
			fmt.Println("missing --name or --model")
			os.Exit(2)
		}
		if err := ctrl.Generate(*name, *model, *spkg, *apkg, *out); err != nil {
			fmt.Println("error:", err)
			os.Exit(1)
		}
		fmt.Println("gen ctrl done")
	case "enums":
		fs := flag.NewFlagSet("gen enums", flag.ExitOnError)
		src := fs.String("src", ".", "source file or directory to scan")
		out := fs.String("out", "internal/enums", "output dir")
		name := fs.String("name", "enums", "generated file base name")
		pkg := fs.String("pkg", "enums", "package name for generated file")
		_ = fs.Parse(args[1:])
		if err := enums.Generate(*src, *out, *name, *pkg); err != nil {
			fmt.Println("error:", err)
			os.Exit(1)
		}
		fmt.Println("gen enums done")
	case "pb":
		fs := flag.NewFlagSet("gen pb", flag.ExitOnError)
		protoDir := fs.String("proto_dir", "proto", "directory containing .proto files")
		goOut := fs.String("go_out", "internal/pb", "go output directory")
		withGW := fs.Bool("with-grpc-gateway", false, "generate grpc-gateway stubs when available")
		_ = fs.Parse(args[1:])
		if err := pb.Generate(*protoDir, *goOut, *withGW); err != nil {
			fmt.Println("error:", err)
			os.Exit(1)
		}
		fmt.Println("gen pb done")
	case "pbentity":
		fs := flag.NewFlagSet("gen pbentity", flag.ExitOnError)
		driver := fs.String("driver", "sqlite", "database driver (sqlite|mysql)")
		dsn := fs.String("dsn", "", "database dsn")
		table := fs.String("table", "", "table name")
		out := fs.String("out", "proto", "proto output directory")
		pkg := fs.String("pkg", "entity", "proto package name")
		file := fs.String("proto", "entity.proto", "proto filename")
		_ = fs.Parse(args[1:])
		if *dsn == "" || *table == "" {
			fmt.Println("missing --dsn or --table")
			os.Exit(2)
		}
		if err := pbentity.Generate(*driver, *dsn, *table, *out, *pkg, *file); err != nil {
			fmt.Println("error:", err)
			os.Exit(1)
		}
		fmt.Println("gen pbentity done")
	case "gateway":
		fs := flag.NewFlagSet("gen gateway", flag.ExitOnError)
		out := fs.String("out", "cmd/gateway/main.go", "output main file")
		secret := fs.String("jwt_secret", "", "JWT secret for auth (optional)")
		rate := fs.Float64("rate", 20, "rate limit RPS")
		burst := fs.Int("burst", 40, "rate limit burst")
		_ = fs.Parse(args[1:])
		if err := gateway.Generate(*out, *secret, *rate, *burst); err != nil {
			fmt.Println("error:", err)
			os.Exit(1)
		}
		fmt.Println("gen gateway done")
	default:
		genUsage()
	}
}
