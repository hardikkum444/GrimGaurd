build:
	@ go build -o bin/GrimGaurd cmd/main.go cmd/app.go

run: build
	@./bin/GrimGaurd

test:
	@ go test ./...
