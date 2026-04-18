run:
	go run ./cmd/app

up:
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f

fmt:
	gofmt -w ./...

