package main

import "fmt"

func main() {
	fmt.Println("\033[32m" + "Welcome to GrimGaurd, the only gaurd your service needs!" + "\033[0m")

	GrimGaurd := NewApp()
	GrimGaurd.Start()
}
