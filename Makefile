.PHONY: build start stop restart status open up logs run test

PORT ?= 8080
export PORT

build:
	go build -o planning-poker .

start: build
	./scripts/start.sh

stop:
	./scripts/stop.sh

restart: stop start

status:
	./scripts/status.sh

open:
	open "http://localhost:$(PORT)"

up: start open

logs:
	tail -f .planning-poker.log

run:
	go run .

test:
	go test ./...
