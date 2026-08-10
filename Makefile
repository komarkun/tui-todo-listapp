APP := tui-todo
BIN := bin/$(APP)

.PHONY: run build test fmt vet check clean

run:
	go run ./cmd/tui-todo

build:
	mkdir -p bin
	go build -o $(BIN) ./cmd/tui-todo

test:
	go test ./...

fmt:
	gofmt -w cmd internal

vet:
	go vet ./...

check: fmt test vet build

clean:
	rm -rf bin
