package main

import (
	"fmt"

	"com.github/krishnatrea/mgit/internal/cli"
)

func main() {
	err := cli.Execute()
	if err != nil {
		fmt.Println("Error:", err)
	}
}
