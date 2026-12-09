.PHONY: fmt lint test coverage go-check web-lint web-typecheck web-test web-check check docker-build

MIN_COVERAGE := 90.0

fmt:
	gofmt -s -w .

lint:
	golangci-lint run ./...

test:
	go test -race -coverprofile=coverage.out ./...

coverage: test
	@total=$$(go tool cover -func=coverage.out | awk '/^total:/ {gsub("%","",$$3); print $$3}'); \
	echo "Total Go coverage: $${total}% (minimum: $(MIN_COVERAGE)%)"; \
	awk -v cov="$${total}" -v min="$(MIN_COVERAGE)" 'BEGIN { if (cov + 0 < min + 0) { exit 1 } }'

go-check: lint coverage

web-lint:
	cd web && npm run lint

web-typecheck:
	cd web && npm run typecheck

web-test:
	cd web && npm run test:coverage

web-check: web-lint web-typecheck web-test

check: go-check web-check

docker-build:
	docker build -t mockguise:local .
