package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"bufio"

)

func main () {
	fmt.Println("Hello World!")
	data,err := os.ReadFile("messages.txt")

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf(string(data))
	fmt.Println(strings.Repeat("-", 50))

	f, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	scanner:= bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}