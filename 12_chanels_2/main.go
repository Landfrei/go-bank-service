package main

import (
	"fmt"
	"sync"
)

type Transaktion struct {
	id     int
	betrag float64
}

func main() {
	Kanal := make(chan Transaktion, 3)
	Ergebnisse := make(chan Transaktion, 3)

	Kanal <- Transaktion{id: 4, betrag: 500.119}
	Kanal <- Transaktion{id: 44, betrag: 6767.449}
	close(Kanal)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for tx := range Kanal {
			fmt.Printf("transaktion empfangen: id=%d, betrag=%.2f\n", tx.id, tx.betrag)
			Ergebnisse <- tx
		}
	}()
	wg.Wait()
	close(Ergebnisse)
	for res := range Ergebnisse {
		fmt.Printf("Transaktion empfangen: id=%d, betrag=%.2f\n", res.id, res.betrag)
	}
}
