package main

import "fmt"

func main() {

	sliceInt := []int{}

	for i := 1; i <= 10; i++ {
		sliceInt = append(sliceInt, i)
	}

	for _, val := range sliceInt {
		if val%2 == 0 {
			fmt.Printf("number %v is Even \n", val)
		} else {
			fmt.Printf("number %v is odd \n", val)
		}
	}
}
