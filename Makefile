.PHONY: run build test migrate clean

run:
	go run cmd/server/main.go

build:
	go build -o bin/gobot cmd/server/main.go

test:
	go test ./...

migrate:
	@echo "Applying migrations..."
	@for file in migrations/*.sql; do \
		echo "Applying $$file"; \
		psql -d gobot_monitoring -f $$file || true; \
	done

clean:
	rm -rf bin/

deps:
	go mod download
	go mod tidy

