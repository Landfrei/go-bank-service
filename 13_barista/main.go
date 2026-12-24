package main

import (
	"fmt"
	"sync"
	"time"
)

type Bestellung struct {
	ID       int
	Betrag   float64
	Getraenk string
	Dauer    time.Duration
}

func main() {
	Bestellungen := 6

	Kasse := make(chan Bestellung, Bestellungen)
	Fertig := make(chan Bestellung, Bestellungen)

	Kasse <- Bestellung{ID: 1, Betrag: 64, Getraenk: "Latte", Dauer: 400 * time.Millisecond}
	Kasse <- Bestellung{ID: 2, Betrag: 47, Getraenk: "Espresso", Dauer: 300 * time.Millisecond}
	Kasse <- Bestellung{ID: 3, Betrag: 89, Getraenk: "Raf", Dauer: 600 * time.Millisecond}
	Kasse <- Bestellung{ID: 4, Betrag: 68, Getraenk: "Moccachino", Dauer: 500 * time.Millisecond}
	Kasse <- Bestellung{ID: 5, Betrag: 75, Getraenk: "Kakao", Dauer: 250 * time.Millisecond}
	Kasse <- Bestellung{ID: 6, Betrag: 40, Getraenk: "Milch", Dauer: 125 * time.Millisecond}
	close(Kasse)

	workers := 4
	var wg sync.WaitGroup

	wg.Add(workers)
	for i := 1; i <= workers; i++ {
		go func(workerID int) {
			defer wg.Done()
			for order := range Kasse {
				fmt.Printf("Barista %d; Bestellung: ID=%d, Betrag=%.2f Septimen, Getraenk=%s\n", workerID, order.ID, order.Betrag, order.Getraenk)
				time.Sleep(order.Dauer)
				Fertig <- order
			}
		}(i)
	}
	wg.Wait()
	close(Fertig)

	var sum float64
	for res := range Fertig {
		sum += res.Betrag
		fmt.Printf("Fertig Bestellung: ID=%d, Betrag=%.2f Septimen, Getraenk=%s\n", res.ID, res.Betrag, res.Getraenk)

	}
	fmt.Printf("Gesamter Betrag: %.2f\n", sum)
}
