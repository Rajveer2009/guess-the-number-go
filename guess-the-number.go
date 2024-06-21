package main

import (
	"os"
	"fmt"
	"strconv"
	"math/rand"
)

func IntToOrdinal(number int) string {
	switch n := number; n {
		case 1:
			return "1st"
		case 2:
			return "2nd"
		case 3:
			return "3rd"
		default:
			return strconv.Itoa(n) + "th"
	}
}

func main() {
	const MAX int = 100

	var guess int
	var tries int = 10
	var number int = rand.Intn(MAX)

	fmt.Println("Welcome to the Number Guessing Game!")

	for guess != number {
		if tries == 0 {
			fmt.Println("Maximum tries attempted!")
			os.Exit(1)
		}

		fmt.Printf("Enter your guess (%d-%d): ", 0, MAX)
		fmt.Scanf("%d", &guess)

		if guess > 100 || guess < 0 {
			fmt.Println("Enter a valid number between 0 and ", MAX)
			tries++
		} else if guess < number {
			fmt.Println("Guess Higher!")
		} else if guess > number {
			fmt.Println("Guess Lower!")
		}

		tries--
	}

	fmt.Print("Congratulations! You guessed the number correct on the ", IntToOrdinal(10 - tries))
	fmt.Println(" try!")
}
