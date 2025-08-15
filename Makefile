lint:
	docker run --rm -itv $(CURDIR):/app -w /app golangci/golangci-lint golangci-lint run controllers/ database/ models/ routes/

test:
	docker compose exec app go test main_test.go

start:
	docker compose up -d

stop:
	docker compose down

ci: start lint test stop