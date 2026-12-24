package main

import (
	"reflect"
	"testing"
)

func TestPotenz(t *testing.T) {
	tests := []struct {
		name     string
		wert     int
		exponent int
		want     int
	}{
		{name: "zero exponent", wert: 5, exponent: 0, want: 1},
		{name: "zero base positive exp", wert: 0, exponent: 3, want: 0},
		{name: "negative base even exp", wert: -2, exponent: 4, want: 16},
		{name: "negative base odd exp", wert: -2, exponent: 3, want: -8},
		{name: "standard power", wert: 3, exponent: 3, want: 27},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := potenz(tc.wert, tc.exponent)
			if got != tc.want {
				t.Fatalf("potenz(%d, %d) = %d, want %d", tc.wert, tc.exponent, got, tc.want)
			}
		})
	}
}

func TestBerechneGlieder(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want []Glied
	}{
		{
			name: "n equals 0",
			n:    0,
			want: []Glied{{expA: 0, expB: 0, BinomKoeffiz: 1}},
		},
		{
			name: "n equals 3",
			n:    3,
			want: []Glied{
				{expA: 3, expB: 0, BinomKoeffiz: 1},
				{expA: 2, expB: 1, BinomKoeffiz: 3},
				{expA: 1, expB: 2, BinomKoeffiz: 3},
				{expA: 0, expB: 3, BinomKoeffiz: 1},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := berechneGlieder(tc.n)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("berechneGlieder(%d) = %+v, want %+v", tc.n, got, tc.want)
			}
		})
	}
}

func TestBerechneWerte(t *testing.T) {
	tests := []struct {
		name string
		a    int
		b    int
		n    int
		want []int
	}{
		{name: "zero a", a: 0, b: 6, n: 3, want: []int{0, 0, 0, 216}},
		{name: "negative a", a: -2, b: 3, n: 2, want: []int{4, -12, 9}},
		{name: "n equals 0", a: 7, b: 11, n: 0, want: []int{1}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			glieder := berechneGlieder(tc.n)
			got := berechneWerte(tc.a, tc.b, glieder)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("berechneWerte(%d, %d, n=%d) = %v, want %v", tc.a, tc.b, tc.n, got, tc.want)
			}
		})
	}
}

func TestBinomSumme(t *testing.T) {
	tests := []struct {
		name string
		a    int
		b    int
		n    int
		want int
	}{
		{name: "zero a", a: 0, b: 6, n: 3, want: 216},
		{name: "basic expansion", a: 2, b: 8, n: 5, want: 100000},
		{name: "negative term", a: -2, b: 3, n: 2, want: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			glieder := berechneGlieder(tc.n)
			werte := berechneWerte(tc.a, tc.b, glieder)

			summe := 0
			for _, w := range werte {
				summe += w
			}

			wantSum := potenz(tc.a+tc.b, tc.n)
			if summe != wantSum || summe != tc.want {
				t.Fatalf("summe = %d, potenz(a+b, n) = %d, want %d", summe, wantSum, tc.want)
			}
		})
	}
}
