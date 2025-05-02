build:
	@ go build -o bin/GoGaurd cmd/main.go

run: build
	@./bin/GoGaurd
