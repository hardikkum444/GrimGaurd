package main

import (
	"fmt"

	"github.com/hardikkum444/GrimGaurd/utils"
)

func main() {
	fmt.Println(utils.Green + "Welcome to GrimGaurd, the only gaurd your service needs!" + utils.Reset)

	GrimGaurd := NewApp()
	GrimGaurd.Start()
}
