package main

import "fmt"

func main() {
	fmt.Println("Welcome to GrimGaurd, the only gaurd your service needs!")

	GrimGaurd := NewApp()
	GrimGaurd.Start()
}
