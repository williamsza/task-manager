.PHONY: build run

build:
	cd cmd/task-manager && go build -o ../../bin/task-manager

run:
	cd cmd/task-manager && go run main.go
