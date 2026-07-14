package main

import "fmt"

// FizzBuzz should print Fizz for multiples of 3, Buzz for 5, FizzBuzz for both.
func FizzBuzz(n int) string {
	if n%3 == 0 {
		return "Fizz"
	} else if n%5 == 0 {
		return "Buzz"
	} else if n%3 == 0 && n%5 == 0 {
		return "FizzBuzz"
	}
	return fmt.Sprint(n)
}

func main() {
	for i := 1; i <= 15; i++ {
		fmt.Println(FizzBuzz(i))
	}
}
