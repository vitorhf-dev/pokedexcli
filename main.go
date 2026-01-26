package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		ok := scanner.Scan()
		if !ok {
			fmt.Println("Error")
			break
		}
		line := scanner.Text()
		lowerline := strings.ToLower(line)
		words := strings.Fields(lowerline)
		if len(words) == 0 {
			continue
		}
		first := words[0]
		fmt.Println("Your command was:", first)

	}
}
