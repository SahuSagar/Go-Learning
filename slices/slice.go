package main

import (
	"fmt"
	"slices"
)

func main() {
	s := []string{}
	// var s []string
	os := []string{"1", "2"}

	s = append(s, "hello")
	s = append(s, "work", "golang")
	s = append(s, os...)

	cs := make([]string, len(s))
	copy(cs, s)
	cs = append(cs, "suso")

	if slices.Contains(cs, "susu") {
		fmt.Println("susu is in the slice")
	} else {
		fmt.Println("susu is not in the slice")
	}

	if slices.Equal(s, cs) {
		fmt.Println("s and cs are equal")
	}

	// fmt.Println(cs)

	// subSlice := s[2:4]

	// fmt.Println(subSlice)

	// fmt.Println(s)
	// fmt.Println(s == nil)
	// fmt.Println(len((s)))

	// a := make([]int, 2)
	// a[0] = 36
	// a[1] = 45
	// a[2] = 90
	// fmt.Println(a)
	// fmt.Println(len(a))
	// fmt.Println(cap(a))

	// twoD := make([][]int, 3)
	// for i := range 3 {
	// 	innerLen := len(twoD)
	// 	twoD[i] = make([]int, innerLen)
	// 	for j := range innerLen {
	// 		twoD[i][j] = i + j
	// 	}
	// }
	// fmt.Println("2d: ", twoD)

	x := [2]int{1, 2}
	ss := x[:]
	ss = append(ss, 4, 4, 5)

	ssb := make([]int, len(x))
	copy(ssb, x[:])
	ssb[1] = 100
	ssb = append(ssb, 447)
	fmt.Println(ssb)
	// fmt.Println(ss)
	// fmt.Println(x)

}
