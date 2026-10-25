package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func main() {
	outputMsg := "Hello worlddddd"
	fmt.Println(outputMsg)

	_, err := os.Stdout.Write([]byte(outputMsg))
	if err != nil {
		panic(err)
	}
	printThroughSyscall("\nHello from the syscall\n")
	printWithoutGoWrapper("\nHello from the syscall without the wrapper api\n")
}

func printThroughSyscall(message string) {
	_, err := syscall.Write(1, []byte(message))
	if err != nil {
		panic(err)
	}
}

func printWithoutGoWrapper(msg string) {
	message := []byte(msg)
	r1, _, errno := syscall.Syscall(
		syscall.SYS_WRITE,
		uintptr(1),
		uintptr(unsafe.Pointer(&message[0])),
		uintptr(len(message)),
	)

	if errno != 0 {
		panic(errno)
	}

	if int(r1) != len(message) {
		fmt.Printf("Only wrote %d bytes out of % bytes from the message", r1, len(message))
	}
}
