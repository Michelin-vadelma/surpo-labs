package main

import "testing"

func TestIntegerPower(t *testing.T) {
	result := integerPower(2, 5)

	if result != 32 {
		t.Errorf("Ожидалось 32, получено %d", result)
	}
}

func TestZeroExponent(t *testing.T) {
	result := integerPower(5, 0)

	if result != 1 {
		t.Errorf("Ожидалось 1, получено %d", result)
	}
}
