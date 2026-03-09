.PHONY: build fmt run-local

build:
	go build ./...

fmt:
	gofmt -w cmd internal pkg

run-local:
	bash scripts/run-local.sh
