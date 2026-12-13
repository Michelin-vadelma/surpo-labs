package main

import "testing"

func TestIntegerPower(t *testing.T) {
	result := integerPower(2, 5)

	if result != 32 {
		t.Errorf("Ожидалось 32, получено %d", result)
	}
}
