file ?= task.json

## run CLI task manager
run-cli: 
	go run ./cmd/todo_cli/main.go -f="$(file)" $(args)


build-cli:
	go build -o task-cli ./cmd/todo_cli/main.go 