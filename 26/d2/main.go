package main

import (
	"fmt"
	"os"
)

func rf(p string) string {
	data, err := os.ReadFile(p)
	if err != nil {
		panic(err)
	}
	s := string(data)

	return s
}

func mod6(x, y int) int {
	i := ((y - x) + 6) % 6

	if i == 0 {
		return 6
	}

	return i
}

func main() {
	s := rf("input.txt")
	// s := "roygbv" // 11
	// s := "vbgyor" // 30
	// s := "vvvvvv" // 35

	// red (r), orange (o), yellow (y), green (g), blue (b), and violet (v)
	c := map[rune]int{'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6}
	t := 0
	p := 'r'

	for _, r := range s {
		i := mod6(c[p], c[r])
		t += i
		fmt.Println(string(p), string(r), i, t)
		p = r
	}

	fmt.Println("totalt:", t)
}
