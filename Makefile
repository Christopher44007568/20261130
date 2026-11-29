.PHONY: render test

render:
	go run ./cmd/roofgarden -out artifacts

test:
	go test ./...
