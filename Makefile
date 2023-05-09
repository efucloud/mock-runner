




.PHONY: build
build:
	 GOARCH=amd64 GOOS=linux  CGO_ENABLED=0 go build  -o  ./build/mock-runner  ./cmd/start.go

.PHONY: image
image: build
	docker build . -t efucloud/mock-runner:v1.0

.PHONY: build
push: image
	docker push efucloud/mock-runner:v1.0
