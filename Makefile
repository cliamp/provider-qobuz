.PHONY: build test check install

build:
	cliamp plugins build .

test:
	go test ./...

check: test build
	cliamp plugins check qobuz.wasm
	cliamp plugins test qobuz.wasm

install: check
	cliamp plugins install ./qobuz.wasm
