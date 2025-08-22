build:
	go build -o build/urlshortener

run:
	go run main.go

test:
	go test -v ./...

docker_compose_up:
	docker compose -p urlshortener up -d