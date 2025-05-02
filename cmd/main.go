package main

import "fmt"

func main() {
	fmt.Println("Welcome to GrimGaurd, the only gaurd your service needs!")
	port := "8081"

	app := NewApp(port)
	app.Start()
}
