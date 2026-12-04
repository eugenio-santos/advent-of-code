package main

import (
	"bufio"
	"fmt"
	"os"
)

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}

func main() {
	// lines, err := readLines("test.txt")
	lines, err := readLines("input.txt")

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	rowCount := len(lines)
	colCount := len(lines[0])

	fmt.Println(rowCount, colCount)

	s := 0

	for li, l := range lines[:rowCount-1] {
		// fmt.Println("li", li, l)
		for ci, c := range l[:colCount-1] {
			// fmt.Println("ci", li, ci, string(c))
			if c == '.' {
				continue
			}
			// fmt.Println("pound")
			for i := 1; li+i <= rowCount-1 && ci+i <= colCount-1; i++ {
				fmt.Println("dd", i, li+i, rowCount-1, ci+i, colCount-1)
				fmt.Println("S tl", li, ci, "tr", li, ci+i, string(lines[li][ci+i]), "br", li+i, ci+i, string(lines[li+i][ci+i]), "bl", li+i, ci, string(lines[li+i][ci]))
				// fmt.Println("looking", i, string(lines[li+i][i+ci]))
				if l[ci+i] == '#' &&
					lines[li+i][ci+i] == '#' &&
					lines[li+i][ci] == '#' {
					fmt.Println("S inc")
					s++
				}

				// part 2
				for j := 1; li+i+j <= rowCount-1 && ci-j >= 0; j++ {
					fmt.Println("R tl", li, ci, "tr", li+j, ci+i, string(lines[li+j][ci+i]), "br", li+i, ci+i-j, string(lines[li+i+j][ci+i-j]), "bl", li+i, ci-j, string(lines[li+i][ci-j]))
					if lines[li+j][ci+i] == '#' &&
						lines[li+i+j][ci+i-j] == '#' &&
						lines[li+i][ci-j] == '#' {
						fmt.Println("inc")
						s++
					}
				}
				// part 2

			}
		}

	}

	fmt.Println("sol:", s)
}
