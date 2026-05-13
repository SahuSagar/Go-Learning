package main

import (
	"fmt"
	"os"
)

func main() {
	defer fmt.Println("3======")
	defer fmt.Println("2======")
	defer fmt.Println("1======")
	fmt.Println("defer in golang ======")

	// path := filepath.Join(os.TempDir(), "demo.txt")
	// f := createFile(path)
	// defer closeFile(f)
	// writeFile(f)

}

func createFile(p string) *os.File {
	fmt.Println("Creating ==================")
	f, err := os.Create(p)
	if err != nil {
		panic(err)
	}
	return f
}

func writeFile(f *os.File) {
	fmt.Println("writing ===============")
	fmt.Fprintln(f, "hell yaaa")
}

func closeFile(f *os.File) {
	fmt.Println("closing ============")
	err := f.Close()
	if err != nil {
		panic(err)
	}
}
