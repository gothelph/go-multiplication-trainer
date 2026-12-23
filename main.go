// Interactive multiplication practice with a score at the end.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	count := flag.Int("count", 10, "number of questions (1..100)")
	max := flag.Int("max", 10, "largest factor (1..100)")
	flag.Parse()
	if flag.NArg() != 0 || *count < 1 || *count > 100 || *max < 1 || *max > 100 {
		fmt.Fprintln(os.Stderr, "Use -count 1..100 and -max 1..100; no positional arguments.")
		os.Exit(1)
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	input := bufio.NewScanner(os.Stdin)
	correct, answered := 0, 0
	fmt.Println("Multiplication practice. Enter an integer or q to stop.")
questions:
	for question := 1; question <= *count; question++ {
		a, b := rng.Intn(*max)+1, rng.Intn(*max)+1
		for {
			fmt.Printf("%d/%d: %d x %d = ", question, *count, a, b)
			if !input.Scan() {
				fmt.Println()
				break questions
			}
			text := strings.TrimSpace(input.Text())
			if strings.EqualFold(text, "q") {
				break questions
			}
			answer, err := strconv.Atoi(text)
			if err != nil {
				fmt.Println("Please enter a whole number or q.")
				continue
			}
			answered++
			if answer == a*b {
				correct++
				fmt.Println("Correct!")
			} else {
				fmt.Printf("The correct answer is %d.\n", a*b)
			}
			break
		}
	}
	if err := input.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Input error:", err)
		os.Exit(1)
	}
	fmt.Printf("Score: %d/%d answered; planned: %d\n", correct, answered, *count)
	if answered > 0 {
		fmt.Printf("Accuracy: %.1f%%\n", 100*float64(correct)/float64(answered))
	}
}
