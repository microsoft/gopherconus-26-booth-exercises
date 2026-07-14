package main

import "fmt"

func processOrder(items []string, prices []float64, quantities []int) {
	total := 0.0
	for i := 0; i < len(items); i++ {
		total = total + prices[i]*float64(quantities[i])
	}
	fmt.Println("Total: " + fmt.Sprintf("%f", total))
}

func main() {
	processOrder([]string{"pen", "book"}, []float64{1.5, 12.0}, []int{3, 2})
}
