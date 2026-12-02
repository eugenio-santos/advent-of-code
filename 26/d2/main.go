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
	// s := "rybryb" // 32
	// s := "vrvbvg"     // 33
	// s := "groovyyoyo" // 55
	// s := "roygbvroygbvroygbv" // 103

	// red (r), orange (o), yellow (y), green (g), blue (b), and violet (v) - rvbgyo
	c := map[rune]int{'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6}
	t := 0
	p := 'r'

	l := map[rune]int{}

	for _, r := range s {
		l[r] += 1
	}

	for _, r := range "rvbgyo" {
		if l[r] != 0 {
			t += mod6(c[p], c[r]) + (l[r]-1)*6
			p = r
		}
	}

	fmt.Println("total:", t)
}
