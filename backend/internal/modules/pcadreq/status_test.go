package pcadreq

import "testing"

func TestStatusBlocksEdit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status string
		want   bool
	}{
		{status: "A", want: false},
		{status: " F ", want: true},
		{status: "c", want: true},
		{status: "e", want: true},
		{status: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			t.Parallel()
			if got := StatusBlocksEdit(tt.status); got != tt.want {
				t.Fatalf("StatusBlocksEdit(%q)=%v, want %v", tt.status, got, tt.want)
			}
		})
	}
}
