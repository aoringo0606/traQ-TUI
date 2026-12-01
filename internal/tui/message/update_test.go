package message

import "testing"

func TestMessageMaxOffset(t *testing.T) {
	for _, tt := range []struct{ total, height, want int }{{100, 20, 80}, {30, 10, 20}, {10, 10, 0}, {5, 20, 0}, {0, 20, 0}, {100, 0, 0}, {100, -1, 0}} {
		if got := messageMaxOffset(tt.total, tt.height); got != tt.want {
			t.Errorf("messageMaxOffset(%d,%d): got %d, want %d", tt.total, tt.height, got, tt.want)
		}
	}
}

func TestClampOffset(t *testing.T) {
	for _, tt := range []struct{ offset, limit, want int }{{10, 20, 10}, {30, 20, 20}, {20, 20, 20}, {-5, 20, 0}, {10, 0, 0}} {
		if got := clampOffset(tt.offset, tt.limit); got != tt.want {
			t.Errorf("clampOffset(%d,%d): got %d, want %d", tt.offset, tt.limit, got, tt.want)
		}
	}
}
