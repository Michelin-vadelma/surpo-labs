package main

func integerPower(base int, exponent uint) int {
	result := 1

	for i := uint(0); i < exponent; i++ {
		result *= base
	}

	return result
}
