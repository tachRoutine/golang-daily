package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	n, _ := fmt.Println("Just playing around the the std files")
	fmt.Println("number of bytes written from the first message: ", n)
	fmt.Fprintln(os.Stdout, readingStdin())

	

}

func readingStdin()string{
	data,_ := io.ReadAll(os.Stdin)
	return string(data)
}
