package stagingpireqpar

import "testing"

func TestNextDocumento(t *testing.T) {
	tests := []struct {
		name      string
		documents []string
		want      string
	}{
		{
			name:      "sem documentos",
			documents: nil,
			want:      "",
		},
		{
			name:      "maior sem barra",
			documents: []string{"REQ:0000025", "REQ:0000024"},
			want:      "REQ:0000025/002",
		},
		{
			name:      "maior com barra sequencia sufixo",
			documents: []string{"REQ:0000025", "REQ:0000025/002"},
			want:      "REQ:0000025/003",
		},
		{
			name:      "sequencia mantendo largura do sufixo",
			documents: []string{"REQ:0000025/009"},
			want:      "REQ:0000025/010",
		},
		{
			name:      "ignora documentos vazios",
			documents: []string{"", "  ", "REQ:0000025"},
			want:      "REQ:0000025/002",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nextDocumento(tt.documents); got != tt.want {
				t.Fatalf("nextDocumento() = %q, want %q", got, tt.want)
			}
		})
	}
}
