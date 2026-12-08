default:
    @just --list

# build the binary into ./pilar
build:
    go build -o pilar .

# run the tests with the race detector
test:
    go test -race ./...

# run golangci-lint with the repository's config
lint:
    golangci-lint run -c .golangci.yml

# fail when go.mod or go.sum is not tidy
tidy-check:
    go mod tidy -diff

# what CI runs
ci: lint test tidy-check build
