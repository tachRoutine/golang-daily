package main

import (
	"fmt"
	"os"
	"syscall"
)

func main() {
	outputMsg := "Hello worlddddd"
	fmt.Println(outputMsg)

	_, err := os.Stdout.Write([]byte(outputMsg))
	if err != nil {
		panic(err)
	}
	printThroughSyscall("\nHello from the syscall\n")
}

func printThroughSyscall(message string) {
	_, err := syscall.Write(1, []byte(message))
	if err != nil {
		panic(err)
	}
}
