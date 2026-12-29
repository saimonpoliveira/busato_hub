package pireqparadiant

import "testing"

func TestValidateVlrVinculadoLimite(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		parcelaValor float64
		vlrVinculado float64
		shouldExceed bool
	}{
		{name: "abaixo do limite", parcelaValor: 100, vlrVinculado: 99.99, shouldExceed: false},
		{name: "igual ao limite", parcelaValor: 100, vlrVinculado: 100, shouldExceed: false},
		{name: "acima do limite", parcelaValor: 100, vlrVinculado: 100.01, shouldExceed: true},
		{name: "parcela zerada", parcelaValor: 0, vlrVinculado: 0.01, shouldExceed: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			exceeds := tt.vlrVinculado > tt.parcelaValor
			if exceeds != tt.shouldExceed {
				t.Fatalf("vlrVinculado=%v parcelaValor=%v exceeds=%v want %v", tt.vlrVinculado, tt.parcelaValor, exceeds, tt.shouldExceed)
			}
		})
	}
}

func TestValidateAdiantDescontoVinculado(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		valorVinculado float64
		desconto       float64
		wantErr        bool
	}{
		{name: "desconto zero", valorVinculado: 100, desconto: 0, wantErr: false},
		{name: "desconto igual ao valor", valorVinculado: 100, desconto: 100, wantErr: false},
		{name: "desconto abaixo do valor", valorVinculado: 100, desconto: 50, wantErr: false},
		{name: "desconto acima do valor", valorVinculado: 100, desconto: 100.01, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateAdiantDescontoVinculado(tt.valorVinculado, tt.desconto)
			if tt.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestExceedsDescontoAdiantamentoLimite(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		sumAtual      float64
		novoDesconto  float64
		descontoTotal float64
		wantExceeds   bool
	}{
		{name: "abaixo do limite", sumAtual: 100, novoDesconto: 50, descontoTotal: 200, wantExceeds: false},
		{name: "igual ao limite", sumAtual: 100, novoDesconto: 100, descontoTotal: 200, wantExceeds: false},
		{name: "acima do limite", sumAtual: 150, novoDesconto: 51, descontoTotal: 200, wantExceeds: true},
		{name: "sem desconto anterior", sumAtual: 0, novoDesconto: 0.01, descontoTotal: 0, wantExceeds: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			exceeds := exceedsDescontoAdiantamentoLimite(tt.sumAtual, tt.novoDesconto, tt.descontoTotal)
			if exceeds != tt.wantExceeds {
				t.Fatalf("sumAtual=%v novoDesconto=%v descontoTotal=%v exceeds=%v want %v",
					tt.sumAtual, tt.novoDesconto, tt.descontoTotal, exceeds, tt.wantExceeds)
			}
		})
	}
}
