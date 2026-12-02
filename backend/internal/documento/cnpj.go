package documento

import "fmt"

const (
	CPF  = "cpf"
	CNPJ = "cnpj"
)

// ValidarCPF aceita o número com ou sem máscara.
func ValidarCPF(valor string) bool {
	digitos := somenteDigitos(valor)
	if len(digitos) != 11 || todosIguais(digitos) {
		return false
	}
	dv1 := digitoMod11(digitos[:9], pesoDecrescente(10, 9))
	dv2 := digitoMod11(digitos[:10], pesoDecrescente(11, 10))
	return digitos[9] == dv1 && digitos[10] == dv2
}

// Classificar devolve o tipo e os dígitos de um CPF ou CNPJ válido.
func Classificar(valor string) (tipo, digitos string, err error) {
	digitos = somenteDigitos(valor)
	switch {
	case ValidarCPF(digitos):
		return CPF, digitos, nil
	case ValidarCNPJ(digitos):
		return CNPJ, digitos, nil
	default:
		return "", "", fmt.Errorf("cpf ou cnpj inválido")
	}
}

// ValidarCNPJ aceita o número com ou sem máscara.
func ValidarCNPJ(valor string) bool {
	digitos := somenteDigitos(valor)
	if len(digitos) != 14 || todosIguais(digitos) {
		return false
	}
	dv1 := digitoMod11(digitos[:12], []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})
	dv2 := digitoMod11(digitos[:13], []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})
	return digitos[12] == dv1 && digitos[13] == dv2
}

// DigitosCNPJ devolve os 14 dígitos quando o CNPJ é válido.
func DigitosCNPJ(valor string) (string, bool) {
	digitos := somenteDigitos(valor)
	if !ValidarCNPJ(digitos) {
		return "", false
	}
	return digitos, true
}

func somenteDigitos(valor string) string {
	saida := make([]byte, 0, len(valor))
	for i := 0; i < len(valor); i++ {
		if valor[i] >= '0' && valor[i] <= '9' {
			saida = append(saida, valor[i])
		}
	}
	return string(saida)
}

func todosIguais(digitos string) bool {
	for i := 1; i < len(digitos); i++ {
		if digitos[i] != digitos[0] {
			return false
		}
	}
	return true
}

func pesoDecrescente(inicio, quantidade int) []int {
	pesos := make([]int, quantidade)
	for i := 0; i < quantidade; i++ {
		pesos[i] = inicio - i
	}
	return pesos
}

func digitoMod11(digitos string, pesos []int) byte {
	soma := 0
	for i := 0; i < len(digitos) && i < len(pesos); i++ {
		soma += int(digitos[i]-'0') * pesos[i]
	}
	resto := soma % 11
	if resto < 2 {
		return '0'
	}
	return byte('0' + (11 - resto))
}
