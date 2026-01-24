package main

import (
	"fmt"
	"os"

	"github.com/HigorRamosM/github-activity/api"
)

func main() {
	args := os.Args
	if len(args) < 2 || len(args) > 2 {
		fmt.Println("Use: github-activity <usename>")
		return
	}
	api.Init(args)
}
