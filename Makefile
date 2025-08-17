.PHONY: build cli forge_demo clean dev-validate build-sh

PROJECT ?= forge_demo
MODULE ?= github.com/example/$(PROJECT)

build:
	go build ./...

cli:
	go install ./cmd/forge

testapp: cli
	FORGE_REPLACE=$(PWD) forge new $(PROJECT) --module $(MODULE) --with-db --with-redis --with-docker --with-k8s
	cd $(PROJECT) && go mod tidy && go build ./...

dev-validate: build testapp
	@echo "Validation OK"

clean:
	rm -rf $(PROJECT)

build-sh:
	./build.sh $(PROJECT)


