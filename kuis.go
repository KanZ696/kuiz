package main

import "fmt"

func rataRata() {
	nilai := []float64{70, 55, 80, 60, 90}
	var total float64
	for _, v := range nilai{
		total += v
	}
	hasil := total / float64(len(nilai))
	fmt.Println(hasil)
}



