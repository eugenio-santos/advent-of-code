package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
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

func buildHighest(i int, s []int, m map[int]int) {
	iv := m[i]
	if i == s[0] || i == s[1] || i == s[2] {
		return
	}
	if i != s[0] && iv > m[s[0]] {
		s[0] = i
		return
	}
	if i != s[1] && iv > m[s[1]] {
		s[1] = i
		return
	}
	if i != s[2] && iv > m[s[2]] {
		s[2] = i
		return
	}
}

func main() {
	// lines, err := readLines("test.txt")
	lines, err := readLines("input.txt")

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	sol := []int{0, 0, 0}
	m := map[int]int{}

	for i, line := range lines {
		ll, _ := strconv.Atoi(line)
		m[ll] = m[ll] + 1
		fmt.Println(i, line, sol)
		buildHighest(ll, sol, m)
		fmt.Println(m)
	}

	fmt.Println("sol: ", sol[0]*sol[1]*sol[2])
}
