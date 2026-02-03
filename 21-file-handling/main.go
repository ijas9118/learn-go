package main

import (
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("example.txt")
	if err != nil {
		panic(err)
	}

	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		panic(err)
	}

	fmt.Println(fileInfo.Name())
	fmt.Println(fileInfo.Size())
	fmt.Println(fileInfo.Mode())
	fmt.Println(fileInfo.ModTime())
	fmt.Println(fileInfo.IsDir())

	// Read file contents into a buffer
	buffer := make([]byte, fileInfo.Size())
	_, err = file.Read(buffer)
	if err != nil {
		panic(err)
	}

	fmt.Println("Data:", string(buffer))

	// Read file all at once with ReadFile method
	data, err := os.ReadFile("example.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println(string(data))

	// Write to file
	file, err = os.Create("example2.txt")
	if err != nil {
		panic(err)
	}

	defer file.Close()

	_, err = file.WriteString("Hello World")
	if err != nil {
		panic(err)
	}

}
