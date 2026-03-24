package mathlib

import "testing"

func TestIsAdult(t *testing.T) {
	tests := []struct {
		age  int
		want bool
	}{
		{age: 20, want: true},
		// {age: 18, want: true},
		{age: 15, want: false},
	}

	for _, tt := range tests {
		if got := IsAdult(tt.age); got != tt.want {
			t.Errorf("IsAdult(%d) = %v; want %v", tt.age, got, tt.want)
		}
	}
}
