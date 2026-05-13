package main

import (
	"fmt"
)

func main() {
	fmt.Println("strings ===========")
	// s := "golang"
	// fmt.Println(len(s))
	// fmt.Println(utf8.RuneCountInString(s))

	// for idx, runeValue := range s {
	// 	fmt.Printf("%#U starts at %d\n", runeValue, idx)
	// }

	// for i, w := 0, 0; i < len(s); i += w {
	// 	runeValue, width := utf8.DecodeRuneInString(s[i:])
	// 	fmt.Printf("%#U starts at %d\n", runeValue, i)
	// 	w = width

	// 	examineRune(runeValue)
	// }

	// data := "banana,apple,orange"
	// parts := strings.Split(data, ",")
	// fmt.Println(parts)

	// var r rune = 's'
	var r1 rune
	r1 = 'r'
	fmt.Println(r1)
	// fmt.Println(string(r1))
	// fmt.Printf("%c\n", r1)

	s := "sahil"
	runes := []rune(s)
	fmt.Println(runes)
	fmt.Printf("%c\n", runes[0])
	// fmt.Println(s)

}

func examineRune(r rune) {

	if r == 't' {
		fmt.Println("found tee")
	} else if r == 'ส' {
		fmt.Println("found so sua")
	}
}
