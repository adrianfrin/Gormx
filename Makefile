.PHONY: tidy test vet race lint check

tidy:
	go mod tidy

test:
	go test ./...

vet:
	go vet ./...

race:
	go test -race ./...

lint:
	golangci-lint run ./...

check: tidy test vet race lint

