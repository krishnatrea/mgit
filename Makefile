APP_NAME := mgit
CRED_NAME := mgit-cred

CMD_DIR := cmd
BIN_DIR := bin

GO := go
GOFLAGS := -trimpath

DARWIN_LDFLAGS := -linkmode=external -extldflags=-Wl,-uuid


.PHONY: all build clean install run test vet

all: build

build:
	@mkdir -p bin
	GOOS=darwin GOARCH=arm64 \
	go build -ldflags="$(DARWIN_LDFLAGS)" -o bin/mgit ./cmd/mgit
	GOOS=darwin GOARCH=arm64 \
	go build -ldflags="$(DARWIN_LDFLAGS)" -o bin/mgit-cred ./cmd/mgit-cred


run: build
	./$(BIN_DIR)/$(APP_NAME)


clean:
	$(GO) clean -cache -modcache
	rm -rf $(BIN_DIR)

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...
