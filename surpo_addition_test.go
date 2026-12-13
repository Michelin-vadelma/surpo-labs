package main

import "testing"

func TestAddition(t *testing.T) {
	result := add(5, 3)

	if result != 8 {
		t.Errorf("Ожидалось 8, получено %d", result)
	}
}
