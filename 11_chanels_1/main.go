package main

import (
	"fmt"
	"sync"
)

// die Transaktion - транзакція
type Transaktion struct {
	ID     int
	Betrag float64 // der Betrag - сума
}

func main() {
	Kanal := make(chan Transaktion) // der Kanal - канал
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for tx := range Kanal {
			fmt.Printf("Transaktion empfangen: ID=%d, Betrag=%.2f, \n", tx.ID, tx.Betrag) // Transaktion empfangen - транзакція отримана
		}
	}()
	// Transaktionen senden - надіслати транзакції
	Kanal <- Transaktion{ID: 1, Betrag: 100.0}
	Kanal <- Transaktion{ID: 2, Betrag: 250.50}
	Kanal <- Transaktion{ID: 3, Betrag: 500.67}
	close(Kanal) // den Kanal schließen - закрити канал
	wg.Wait()
	fmt.Println("Alle Transaktionen erfolgreich gemacht") // Alle Transaktionen erfolgreich gemacht - всі транзакції успішно виконані
}
