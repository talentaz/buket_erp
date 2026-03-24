.PHONY: lint
lint:
	golangci-lint run  --config=.golangci.yml --timeout=180s ./...

.PHONY: run-migrate
run-migrate-local:
	sql-migrate up -env="local"

.PHONY: generaet-swagger
generate-swagger:
	swag init -g=./cmd/main.go