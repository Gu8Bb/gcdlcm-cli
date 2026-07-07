package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usageText = `usage: gcdlcm <int> [<int> ...]
       gcdlcm --stdin`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "gcdlcm:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		_, err := fmt.Fprintln(stdout, usageText)
		return err
	}

	var (
		values []int64
		err    error
	)

	switch {
	case len(args) == 0:
		values, err = scanNumbers(stdin)
	case len(args) == 1 && args[0] == "--stdin":
		values, err = scanNumbers(stdin)
	default:
		values, err = parseNumbers(args)
	}
	if err != nil {
		return err
	}
	if len(values) == 0 {
		return fmt.Errorf("no integers provided")
	}

	gcd, err := GCD(values...)
	if err != nil {
		return err
	}
	lcm, err := LCM(values...)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(stdout, "gcd=%d\nlcm=%d\n", gcd, lcm)
	return err
}

func parseNumbers(args []string) ([]int64, error) {
	numbers := make([]int64, 0, len(args))
	for _, arg := range args {
		fields := strings.Fields(arg)
		for _, field := range fields {
			value, err := strconv.ParseInt(field, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("parse %q: %w", field, err)
			}
			numbers = append(numbers, value)
		}
	}
	return numbers, nil
}

func scanNumbers(reader io.Reader) ([]int64, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanWords)
	var numbers []int64
	for scanner.Scan() {
		token := scanner.Text()
		value, err := strconv.ParseInt(token, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse %q: %w", token, err)
		}
		numbers = append(numbers, value)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return numbers, nil
}
