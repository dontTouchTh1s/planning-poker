.PHONY: build start stop restart status open up logs run test verify e2e docker-build docker-run docker-stop

PORT ?= 8080
export PORT

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

build:
	go build -ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)" -o planning-poker .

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

verify:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "gofmt needed" && exit 1)
	go vet ./...
	go test -race ./...
	go build ./...

e2e:
	npm install --no-audit --no-fund
	npx playwright install chromium
	npm run test:e2e

docker-build:
	docker build --build-arg VERSION=$(VERSION) --build-arg COMMIT=$(COMMIT) --build-arg DATE=$(DATE) -t planning-poker:local .

docker-run: docker-build
	docker compose up -d --force-recreate

docker-stop:
	docker compose down
