.PHONY: build test doctor

build:
	go build -o m908ctl .

test:
	go test ./...

doctor: build
	./m908ctl doctor
