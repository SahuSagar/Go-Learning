package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	// println("io in golang =======")
	// read()
	// write()
	// closing()
	// copy()
	// readAll()
	// writeString()
	// limitReader()
	// multiReader()
	// multiWriter()
	// teeReader()
	// pipe()
	// seReader()
	createFile()
}

// io.Reader interface
func read() {
	reader := strings.NewReader("golang is easy")

	buf := make([]byte, 1)

	for {
		n, err := reader.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("error =====", err)
		}
		// println("Read", n, "bytes:", string(buf[:n]))
		fmt.Printf("Read %d bytes: %s\n", n, buf[:n])
	}
}

// io.Writer interface
func write() {
	data := []byte("Hello, World!\n")

	n, err := os.Stdout.Write(data)
	if err != nil {
		fmt.Println("Error =====", err)
		return
	}
	fmt.Printf("Wrote %d bytes\n", n)
}

// io.Closer interface
func closing() {
	file, err := os.OpenFile("test.txt", os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Println("err=====", err)
	}

	s := []byte("hell yaaa")

	file.Write(s)

	defer file.Close()
}

// io.Copy function
func copy() {
	r := strings.NewReader("golanggggggggg")

	if written, err := io.Copy(os.Stdout, r); err != nil {
		fmt.Println("Error =====", err)
	} else {
		fmt.Printf("\nCopied %d bytes\n", written)
	}
}

// io.ReadAll function
func readAll() {
	re := strings.NewReader("hello motherfucker")

	data, err := io.ReadAll(re)
	if err != nil {
		fmt.Println("Error =====", err)
	} else {
		fmt.Printf("Read all data: %s\n", data)
	}
}

// io.WriteString function
func writeString() {
	n, err := io.WriteString(os.Stdout, "office peliya")
	if err != nil {
		fmt.Println("Error =====", err)
	}
	fmt.Printf("\nWrote %d bytes\n", n)
}

// io.LimitReader function
func limitReader() {
	r := strings.NewReader("office mithas")

	res := io.LimitReader(r, 6)

	data, err := io.ReadAll(res)
	if err != nil {
		fmt.Println("Error =====", err)
	} else {
		fmt.Printf("Read limited data: %s\n", data)
	}

	n, err := io.Copy(os.Stdout, res) // this will not being consumed becuase pipe is empty after reading all data using io.ReadAll
	if err != nil {
		fmt.Println("Error =====", err)
	} else {
		fmt.Printf("\nCopied %d bytes\n", n)
	}

}

// io.MultiReader()
func multiReader() {
	r1 := strings.NewReader("hello ")
	r2 := strings.NewReader("world")

	mr := io.MultiReader(r1, r2)

	data, err := io.ReadAll(mr)
	if err != nil {
		fmt.Println("Error =====", err)
	} else {
		fmt.Printf("Read multi data: %s\n", data)
	}
}

// io.MultiWriter()
func multiWriter() {
	var buf bytes.Buffer

	wr := io.MultiWriter(os.Stdout, &buf)

	io.WriteString(wr, "chapliiiiiiiii")

	fmt.Printf("\n%s\n", buf.String())
}

// io.TeeReader()
func teeReader() {
	re := strings.NewReader("breaking bad")

	var buf bytes.Buffer

	tr := io.TeeReader(re, &buf)

	data, _ := io.ReadAll(tr)

	fmt.Println(string(data))
	fmt.Println(buf.String())
}

// io.Pipe()
func pipe() {
	re, we := io.Pipe()

	go func() {
		defer we.Close()
		io.WriteString(we, "madar****")

	}()

	data, _ := io.ReadAll(re)
	fmt.Println(string(data))
}

// io.SectionReader()
func seReader() {
	re := strings.NewReader("bho****")

	section := io.NewSectionReader(re, 3, 5)
	data, _ := io.ReadAll(section)
	fmt.Println(string(data))
}

func createFile() {
	file, _ := os.Create("output.txt")
	defer file.Close()

	io.WriteString(file, "be*i**o*")

	fl, _ := os.Open("output.txt")
	defer fl.Close()

	data, _ := io.ReadAll(fl)

	fmt.Println(string(data))

}
