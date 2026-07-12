package main

import (
	"fmt"
	"os"
)

func main() {
	n, _ := fmt.Println("Just playing around the the std files")
	fmt.Println("number of bytes written from the first message: ", n)
	fmt.Fprintln(os.Stdout, "Hello stdout!")

}
