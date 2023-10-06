package main

import (
	"fmt"
	"os"
)

//	func main(){
//	    print(art.String("HELLO"))
//	}
func main() {
	// Seed the random number generator for better randomness
	// rand.Seed(time.Now().UnixNano())

	// templates, err := Dictionnaire("standard.txt")
	// if err != nil {
	// 	fmt.Println("Erreur lors de la lecture du fichier de modèles:", err)
	// 	return
	// }

	// if len(templates) == 0 {
	// 	fmt.Println("Aucun modèle trouvé dans le fichier.")
	// 	return
	// }

	// // Choisissez un modèle au hasard
	// //selectedTemplate := templates[rand.Intn(len(templates))]

	// fmt.Println(templates[25])

	// text := "Hello WORD"
	// PrintArt(text)

	// tab, eroor := Dictionnaire("standard.txt")
	// if eroor != nil {
	// 	return
	// }
	// un := tab[33]
	// d:=tab[34]

	if len(os.Args) != 3 {
		fmt.Println("Usage: go run ascii_art.go <text>")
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
		fmt.Println("fichier inexistant")
		return
	}

	dict, _ := Read(mot + ".txt")
	PrintArt(text, dict)

}
