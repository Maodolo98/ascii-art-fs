package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . [STRING] [BANNER]\n")
		fmt.Println("EX: go run . something standard")
		return
	}

	text := os.Args[1]
	Alaligne(text)
	mot := os.Args[2]

	tab := []string{"standard", "shadow", "thinkertoy"}
	var test bool = false
	for _, x := range tab {
		if x == mot {
			test = true
		}
	}
	if !test {
		fmt.Println("Usage: go run . [STRING] [BANNER]\n")
		fmt.Print("EX: go run . something standard")
		return
	}

	dict, _ := Read(mot + ".txt")
	PrintArt(text, dict)

}
