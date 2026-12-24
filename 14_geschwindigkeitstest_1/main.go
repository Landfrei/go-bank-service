package main

import (
	"fmt"
	"time"
)

func main() {
	answers := make(chan string)

	go func() {
		time.Sleep(999 * time.Millisecond)
		answers <- "Passt"
	}()

	select {
	case msg := <-answers:
		fmt.Printf("Erfolg: %s\n", msg)
	case <-time.After(1 * time.Second):
		fmt.Printf("Kaffe oder Tee")

	}
}
