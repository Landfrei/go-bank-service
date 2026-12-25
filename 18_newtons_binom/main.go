package main

import "fmt"

type Eingabe struct {
	A int
	B int
	N int
}

type Glied struct { // das Glied - член алгебраїчного виразу
	expA         int
	expB         int
	BinomKoeffiz int
}

func potenz(wert int, exponent int) int {
	if exponent == 0 {
		return 1
	}
	basis := wert
	for i := 1; i < exponent; i++ {
		wert = wert * basis
	}
	return wert
}

func berechneGlieder(n int) []Glied {
	glieder := make([]Glied, n+1)
	koeffizient := 1
	for k := 0; k <= n; k++ {
		glieder[k] = Glied{
			expA:         n - k,
			expB:         k,
			BinomKoeffiz: koeffizient,
		}
		koeffizient = koeffizient * (n - k) / (k + 1)
	}
	return glieder
}

func berechneWerte(a, b int, glieder []Glied) []int {
	werte := make([]int, len(glieder))
	for i, t := range glieder {
		werte[i] = potenz(a, t.expA) * potenz(b, t.expB) * t.BinomKoeffiz
	}
	return werte
}

func druckeAlles(index int, glieder []Glied, werte []int, a, b, n int) {
	fmt.Printf("%d)   (%d+%d)^%d\n", index+1, a, b, n)
	for r, t := range glieder {
		if t.BinomKoeffiz != 1 || (t.expA == 0 && t.expB == 0) {
			fmt.Print(t.BinomKoeffiz)
		}
		if t.expA == 1 {
			fmt.Print("a")
		} else if t.expA > 1 {
			fmt.Printf("a^%d", t.expA)
		}
		if t.expB == 1 {
			fmt.Print("b")
		} else if t.expB > 1 {
			fmt.Printf("b^%d", t.expB)
		}
		if r < len(glieder)-1 {
			fmt.Print(" + ")
		}
	}
	fmt.Println()
	summe := 0
	for r, wert := range werte {
		summe += wert
		if wert < 0 {
			fmt.Printf("(%d)", wert)
		} else {
			fmt.Print(wert)
		}
		if r < len(werte)-1 {
			fmt.Print(" + ")
		}
	}
	fmt.Printf(" = %d\n\n\n", summe)
}

func main() {
	fmt.Printf("Vereinfacht Newtonsches Binom berechnet in Golang\n\n\n")
	eingaben := []Eingabe{
		{A: 5, B: 70, N: 7},
		{A: 2, B: 15, N: 4},
		{A: 3, B: 9, N: 12},
		{A: 8, B: 8, N: 8},
		{A: 0, B: 6, N: 3},
		{A: 2, B: 8, N: 5},
	}
	for index, eingabe := range eingaben {
		a := eingabe.A
		b := eingabe.B
		n := eingabe.N
		glieder := berechneGlieder(n)
		werte := berechneWerte(a, b, glieder)
		druckeAlles(index, glieder, werte, a, b, n)
	}
}
