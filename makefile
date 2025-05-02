build:
	@ go build -o bin/GoGaurd cmd/main.go cmd/app.go

run: build
	@./bin/GoGaurd
