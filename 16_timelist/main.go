package main

import (
	"fmt"
	"sync"
	"time"
)

type Aufgabe struct {
	ID    int
	Dauer time.Duration
}

func arbeit(kanalein chan<- Aufgabe, zuLang chan<- Aufgabe, kanalaus <-chan Aufgabe, wgp *sync.WaitGroup) {
	defer wgp.Done()
	const TimeLimit = 500 * time.Millisecond
	for tx := range kanalaus {
		fmt.Printf("Aufgabe bekommt: ID=%d, Dauer=%s\n", tx.ID, tx.Dauer)
		done := make(chan struct{})

		go func() {
			time.Sleep(tx.Dauer)
			close(done)
		}()
		select {
		case <-done:
			kanalein <- tx
		case <-time.After(TimeLimit):
			zuLang <- tx
		}
	}
}

func main() {
	Anzahl := 6
	Workers := 3
	Kanal := make(chan Aufgabe, Anzahl)
	Ergebnisse := make(chan Aufgabe, Anzahl)
	Sonstige := make(chan Aufgabe, Anzahl)

	Sliccce := []Aufgabe{
		{ID: 1, Dauer: 541 * time.Millisecond},
		{ID: 2, Dauer: 474 * time.Millisecond},
		{ID: 3, Dauer: 324 * time.Millisecond},
		{ID: 4, Dauer: 642 * time.Millisecond},
		{ID: 5, Dauer: 528 * time.Millisecond},
		{ID: 6, Dauer: 442 * time.Millisecond},
	}

	for tx := range Sliccce {
		Kanal <- Sliccce[tx]
	}
	close(Kanal)

	var wg sync.WaitGroup
	wg.Add(Workers)

	for range Workers {
		go arbeit(Ergebnisse, Sonstige, Kanal, &wg)
	}

	wg.Wait()
	close(Ergebnisse)
	close(Sonstige)

	for res := range Ergebnisse {
		fmt.Printf("Aufgabe erledigt: ID=%d\n", res.ID)
	}

	for late := range Sonstige {
		fmt.Printf("Aufgabe zu dauerbar: ID=%d\n", late.ID)
	}
}
