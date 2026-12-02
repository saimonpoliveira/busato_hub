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

func TestClassificarCPF(t *testing.T) {
	if !ValidarCPF("529.982.247-25") {
		t.Fatal("CPF mascarado deveria ser válido")
	}
	tipo, digitos, err := Classificar("52998224725")
	if err != nil || tipo != CPF || digitos != "52998224725" {
		t.Fatalf("tipo=%s digitos=%s err=%v", tipo, digitos, err)
	}
	if _, _, err := Classificar("111.111.111-11"); err == nil {
		t.Fatal("CPF inválido foi aceito")
	}
	tipo, digitos, err = Classificar("11.222.333/0001-81")
	if err != nil || tipo != CNPJ || digitos != "11222333000181" {
		t.Fatalf("cnpj tipo=%s digitos=%s err=%v", tipo, digitos, err)
	}
}
