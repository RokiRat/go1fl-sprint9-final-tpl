package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{"zero size", 0, 0},
		{"negative size", -10, 0},
		{"positive size", 100, 100},
		{"small size", 1, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.want {
				t.Errorf("generateRandomElements(%d) length = %d, want %d", tt.size, len(got), tt.want)
			}
			for _, v := range got {
				if v <= 0 {
					t.Errorf("generateRandomElements produced non-positive value: %d", v)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"max at beginning", []int{100, 50, 30, 10}, 100},
		{"max at end", []int{10, 20, 30, 100}, 100},
		{"max in middle", []int{5, 100, 50, 1}, 100},
		{"all equal", []int{7, 7, 7, 7}, 7},
		{"large numbers", []int{1, 999999999, 2, 3}, 999999999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	data := []int{1, 50, 3, 100, 5, 200, 7, 10, 300, 15}
	want := 300
	got := maxChunks(data)
	if got != want {
		t.Errorf("maxChunks() = %d, want %d", got, want)
	}

	if maxChunks([]int{}) != 0 {
		t.Error("maxChunks empty should return 0")
	}
}
