package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("files ========")
	fmt.Println(os.Args)
	fmt.Println(len(os.Args))
}
