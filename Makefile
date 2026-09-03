PLUGIN_NAME=hc-discord-plugin
BINARY_NAME=hc-discord-plugin

.PHONY: build test tidy

build:
	go build -o $(BINARY_NAME) .

test:
	go test -count=1 ./...

tidy:
	go mod tidy
