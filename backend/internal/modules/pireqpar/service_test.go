package pireqpar

import (
	"testing"

	"github.com/busato/hub/backend/internal/dto"
)

func TestParcelaHasValorVinculado(t *testing.T) {
	t.Parallel()

	zero := 0.0
	positive := 10.5

	tests := []struct {
		name string
		item *dto.PIReqPar
		want bool
	}{
		{name: "nil valor", item: &dto.PIReqPar{}, want: false},
		{name: "zero", item: &dto.PIReqPar{ValorVinculado: &zero}, want: false},
		{name: "positive", item: &dto.PIReqPar{ValorVinculado: &positive}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := parcelaHasValorVinculado(tt.item); got != tt.want {
				t.Fatalf("parcelaHasValorVinculado()=%v, want %v", got, tt.want)
			}
		})
	}
}
