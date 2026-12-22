PROJECT     := github.com/chipmk/docker-mac-net-connect
SETUP_IMAGE := ghcr.io/chipmk/docker-mac-net-connect/setup
VERSION     := $(shell git describe --tags 2>/dev/null || echo dev)
GO_VERSION  := $(shell awk '$$1 == "golang" { print $$2; exit }' .tool-versions)
LD_FLAGS    := -X $(PROJECT)/version.Version=$(VERSION) -X $(PROJECT)/version.SetupImage=$(SETUP_IMAGE)

.PHONY: run build run-go build-go build-docker build-push-docker go-version vet lint e2e

run: build-docker run-go
build: build-docker build-go

run-go:
	go run -ldflags "$(LD_FLAGS)" $(PROJECT)

build-go:
	go build -ldflags "-s -w $(LD_FLAGS)" $(PROJECT)

build-docker:
	docker build --build-arg GO_VERSION=$(GO_VERSION) -t $(SETUP_IMAGE):$(VERSION) ./client

build-push-docker:
	docker buildx build --build-arg GO_VERSION=$(GO_VERSION) --platform linux/amd64,linux/arm64 --push -t $(SETUP_IMAGE):$(VERSION) -t $(SETUP_IMAGE):latest ./client

go-version:
	@printf '%s\n' "$(GO_VERSION)"

vet:
	go vet ./...
	cd client && GOOS=linux go vet ./...

lint:
	golangci-lint run ./...
	cd client && GOOS=linux golangci-lint run ./...

e2e:
	./scripts/e2e-test.sh
