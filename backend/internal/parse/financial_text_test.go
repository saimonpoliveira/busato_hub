package parse

import "testing"

func TestFinancialText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		input  string
		want   float64
		wantOK bool
	}{
		{name: "vazio", input: "", wantOK: false},
		{name: "espacos", input: "   ", wantOK: false},
		{name: "texto invalido", input: "abc", wantOK: false},
		{name: "decimal brasileiro", input: "209333,00", want: 209333, wantOK: true},
		{name: "com milhar", input: "1.234,56", want: 1234.56, wantOK: true},
		{name: "sem milhar", input: "50,5", want: 50.5, wantOK: true},
		{name: "zero", input: "0,00", want: 0, wantOK: true},
		{name: "com espacos", input: "  209333,00  ", want: 209333, wantOK: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := FinancialText(tt.input)
			if ok != tt.wantOK {
				t.Fatalf("ok=%v want %v", ok, tt.wantOK)
			}
			if ok && got != tt.want {
				t.Fatalf("got %v want %v", got, tt.want)
			}
		})
	}
}
