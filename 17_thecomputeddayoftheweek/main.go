package main

import "fmt"

type Datum struct {
	Tag   int
	Monat int
	Jahr  int
}

var AlleWeltuntergangstage = [13]int{0, 3, 28, 14, 4, 9, 6, 11, 8, 5, 10, 7, 12}

func Weltuntergangstag(Jahr int, Monat int) int {
	if IstSchaltjahr(Jahr) {
		switch Monat {
		case 1:
			return 4
		case 2:
			return 29
		}
	}

	return AlleWeltuntergangstage[Monat]
}

func IstSchaltjahr(Jahr int) bool {
	return (Jahr%4 == 0 && Jahr%100 != 0) || (Jahr%400 == 0)
}

func main() {
	fmt.Println("Hinweis: Dieses Programm berechnet nur den Wochentag und prüft nicht, ob das Datum gültig ist")
	DatenListe := []Datum{
		{Tag: 3, Monat: 5, Jahr: 456},
		{Tag: 28, Monat: 11, Jahr: 3343},
		{Tag: 14, Monat: 1, Jahr: 843},
		{Tag: 1, Monat: 3, Jahr: 2020},
		{Tag: 23, Monat: 3, Jahr: 853},
		{Tag: 10, Monat: 4, Jahr: 66},
		{Tag: 30, Monat: 7, Jahr: 2000},
		{Tag: 18, Monat: 6, Jahr: 2483},
	}
	WochentagsNamen := [7]string{
		"Sonntag",
		"Montag",
		"Dienstag",
		"Mittwoch",
		"Donnerstag",
		"Freitag",
		"Samstag",
	}

	for _, dat := range DatenListe {
		Restjahr := dat.Jahr % 100
		Jahrhundert := dat.Jahr / 100

		i1 := Restjahr / 12
		i2 := Restjahr % 12
		i3 := i2 / 4
		i4 := (5*(Jahrhundert%4) + 2) % 7
		i5 := dat.Tag - Weltuntergangstag(dat.Jahr, dat.Monat)

		Wochentag := (((i1 + i2 + i3 + i4 + i5) % 7) + 7) % 7
		fmt.Printf("Das Datum %d.%d.%d ist %s\n", dat.Tag, dat.Monat, dat.Jahr, WochentagsNamen[Wochentag])
	}
}
