package main

import (
	"fmt"
	"time"
)

func schlafen(dauer time.Duration, fertig chan<- string, nachricht string) {
	time.Sleep(dauer)
	fertig <- nachricht
}

func main() {
	antwort := make(chan string, 3)

	go schlafen(200*time.Millisecond, antwort, "guillotine's awake")

	fmt.Println("main will nicht schlafen!")
	go schlafen(350*time.Millisecond, antwort, "WER hat ihn aufgeweckt")

	msggg := <-antwort
	fmt.Println("Ohhh NEIN", msggg)

}
