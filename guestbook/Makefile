# IMAGE_REPO is required for `image` and `e2e`: <registry>/<project>/guestbook.
IMAGE_REPO ?=
# The commit, plus a timestamp when the tree has uncommitted changes, so an
# e2e run before committing never reuses an older image.
TAG ?= $(shell sha=$$(git rev-parse --short HEAD 2>/dev/null || echo dev); \
	if [ -n "$$(git status --porcelain 2>/dev/null)" ]; then echo "$$sha-dirty-$$(date +%s)"; else echo "$$sha"; fi)
IMAGE := $(IMAGE_REPO):$(TAG)

.PHONY: test image e2e run

test: ## gofmt, vet and unit tests
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt needed"; exit 1; }
	go vet ./...
	go test ./...

image: ## build and push $(IMAGE) with buildctl (needs BUILDKIT_HOST)
	@test -n "$(IMAGE_REPO)" || { echo "set IMAGE_REPO=<registry>/<project>/guestbook"; exit 1; }
	buildctl --addr "$$BUILDKIT_HOST" build \
	  --frontend dockerfile.v0 --local context=. --local dockerfile=. \
	  --opt platform=linux/amd64 \
	  --output type=image,name=$(IMAGE),push=true

e2e: image ## build, push, deploy to the sandbox namespace and test
	IMAGE=$(IMAGE) hack/e2e.sh

run: ## run locally with the in-memory store
	go run .
