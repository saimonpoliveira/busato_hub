package auth

import "testing"

func TestHashPassword(t *testing.T) {
	hash := HashPassword("teste")
	if hash == "" {
		t.Fatal("hash vazio")
	}
	if !CompareHashedPassword("teste", hash) {
		t.Fatalf("comparação hash falhou para %q", hash)
	}
}

func TestVerifyPasswordRejectsWrongPassword(t *testing.T) {
	if VerifyPassword("errada", "123.456") {
		t.Fatal("senha incorreta não deveria ser aceita")
	}
}
