package main

import (
	"os"
	"path/filepath"
)

func main() {
	// fmt.Println("panic in golang ========")
	panic("panic occured =========")

	path := filepath.Join(os.TempDir(), "file")
	_, err := os.Create(path)
	if err != nil {
		panic(err)
	}

}
