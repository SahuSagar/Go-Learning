package main

import (
	_ "embed"
	"fmt"
)

// embed supports only string, byte[], embed.FS

//go:embed hello.txt
var data string

func main() {
	fmt.Println("embed =============")
	fmt.Println(data)

}
