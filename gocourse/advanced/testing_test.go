package advanced

import "testing"

func Add(a, b int) int {
	return a + b
}

func BenchmarkAdd(b *testing.B) {
	for b.Loop() {
		Add(2, 3)
	}
}

func TestAdd(t *testing.T) {
	result := Add(2, 3)
	expected := 5
	if result != expected {
		t.Errorf("Add(2, 3) = %d; want %d", result, expected)
	}

}
