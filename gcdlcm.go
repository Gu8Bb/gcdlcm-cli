package main

import "fmt"

// GCD returns the greatest common divisor of one or more integers.
// Signs are ignored; GCD of an all-zero list is zero.
func GCD(values ...int64) (int64, error) {
	if len(values) == 0 {
		return 0, fmt.Errorf("gcd requires at least one integer")
	}
	result := abs(values[0])
	for _, value := range values[1:] {
		result = gcdPair(result, abs(value))
	}
	return result, nil
}

// LCM returns the least common multiple of one or more integers.
// Signs are ignored; a zero anywhere in the list makes the result zero.
func LCM(values ...int64) (int64, error) {
	if len(values) == 0 {
		return 0, fmt.Errorf("lcm requires at least one integer")
	}
	result := abs(values[0])
	if result == 0 {
		return 0, nil
	}
	for _, value := range values[1:] {
		next := abs(value)
		if next == 0 {
			return 0, nil
		}
		result = (result / gcdPair(result, next)) * next
	}
	return result, nil
}

func gcdPair(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func abs(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}
