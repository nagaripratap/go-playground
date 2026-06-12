package main

import (
	"fmt"
	"os"
	"bufio"
	"strconv"
	"strings"
	"time"
	
)

func main() {

	fmt.Println("Welcome to the Pizza world!")
	fmt.Println("Please enter the rating for the pizza between 1 and 5:")

	reader := bufio.NewReader(os.Stdin)
    
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}
	fmt.Println("Thanks for rating:", input)
    fmt.Printf("The type of input is: %T\n", input)
	// Lets conver The string value to Integer

	numRating, err :=  strconv.ParseFloat(strings.TrimSpace(input), 64)
	if err != nil {
		fmt.Println("Error converting input to number:", err)
		
	} else {
		fmt.Println("Added 1 to the rating:", numRating+1)
		fmt.Println("Hurry We did conversion")

	}
    

	// Blinking

	text := "WARNING: System Overload!"
	interval := 500 * time.Millisecond

	for i := 0; i < 10; i++ {
		// Clear the current line and print the text
		fmt.Printf("\r\033[K%s", text)
		time.Sleep(interval)

		// Clear the current line (makes the text disappear)
		fmt.Print("\r\033[K")
		time.Sleep(interval)
	}
}