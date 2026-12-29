package auth

import "testing"

func TestErpSQLLoginName(t *testing.T) {
	got := erpSQLLoginName("PSGATESTE", "ADM.SISTEMAS")
	if got != "psgateste.adm.sistemas" {
		t.Fatalf("erpSQLLoginName() = %q, want psgateste.adm.sistemas", got)
	}
}

func TestSQLLoginCandidatesPrefersErpFormat(t *testing.T) {
	candidates := sqlLoginCandidates("PSGATESTE", "ADM.SISTEMAS", "ADM.SISTEMAS")
	if len(candidates) == 0 {
		t.Fatal("expected candidates")
	}
	if candidates[0] != "psgateste.adm.sistemas" {
		t.Fatalf("first candidate = %q, want psgateste.adm.sistemas", candidates[0])
	}
}
