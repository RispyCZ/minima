BIN := bin/minima

.PHONY: all build test vet run clean

all: vet test build

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN) .

test:
	go test ./...

vet:
	go vet ./...

# Example: make run ARGS="-target banna -listen :8953"
run: build
	./$(BIN) $(ARGS)

clean:
	rm -rf bin
