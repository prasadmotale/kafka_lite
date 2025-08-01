PROJECT_NAME=kafka
run: build
	@./bin/$(PROJECT_NAME)

build:
	@go build -o bin/$(PROJECT_NAME) .