package documento

import "testing"

func TestValidarCNPJ(t *testing.T) {
	if !ValidarCNPJ("11.222.333/0001-81") {
		t.Fatal("cnpj mascarado deveria ser válido")
	}
	digitos, ok := DigitosCNPJ("11222333000181")
	if !ok || digitos != "11222333000181" {
		t.Fatalf("dígitos = %q ok=%v", digitos, ok)
	}
	if ValidarCNPJ("11.222.333/0001-80") {
		t.Fatal("dígito verificador inválido foi aceito")
	}
}
