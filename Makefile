.PHONY: format format-check lint vet test web-check build run vuln postgres-test
format:
	gofmt -w cmd internal
	cd web && npm run format
format-check:
	@test -z "$$(gofmt -l cmd internal)"
lint:
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run
	cd web && npm run lint
vet:
	go vet ./...
test:
	go test -race ./...
web-check:
	cd tools/qr && go run . -check
	cd web && npm ci && npm run typecheck && npm run lint && npm run lint:i18n && npm run lint:contrast && npm run test:unit && npm run build && npm run check:bundle
build:
	cd web && npm run build
	go build -trimpath -o bin/server ./cmd/server
run: build
	./bin/server
vuln:
	go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
postgres-test:
	bash scripts/postgres-test.sh

.PHONY: api-tools generate openapi-lint generate-check
api-tools:
	cd tools/openapi && npm ci --ignore-scripts
generate: demo-data
	go run -mod=readonly -modfile=tools/sqlc/go.mod github.com/sqlc-dev/sqlc/cmd/sqlc generate
	go run -mod=readonly -modfile=tools/codegen/go.mod github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen --config api/oapi-codegen.yaml api/openapi.yaml
	tools/openapi/node_modules/.bin/openapi-typescript api/openapi.yaml --output web/src/api/gen/schema.ts
openapi-lint:
	tools/openapi/node_modules/.bin/redocly lint --config api/redocly.yaml api/openapi.yaml
	node tools/openapi/check-contract.mjs
generate-check:
	python3 scripts/check-generated.py
	git diff --exit-code -- internal/api/gen web/src/api/gen internal/budget/gen internal/auth/gen web/src/demo

.PHONY: demo-data
demo-data:
	go run ./cmd/demodata
