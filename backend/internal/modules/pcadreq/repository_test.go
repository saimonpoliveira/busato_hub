package pcadreq

import (
	"strings"
	"testing"
)

func TestSearchWhereClauseUsesAliases(t *testing.T) {
	t.Parallel()

	clause := searchWhereClause("0000048", "p2", "s2", "@p1")
	if !strings.Contains(clause, "RTRIM(p2.PCADREQ_COD) LIKE @p1") {
		t.Fatalf("expected p2 pcadreq cod in clause: %s", clause)
	}
	if !strings.Contains(clause, "RTRIM(p2.SPESSOAS_COD) LIKE @p1") {
		t.Fatalf("expected p2 spessoas cod in clause: %s", clause)
	}
	if strings.Contains(clause, "s2.SPESSOAS_COD") {
		t.Fatalf("SPESSOAS uses PES_CODIGO, not SPESSOAS_COD: %s", clause)
	}
}

func TestSearchWhereClauseIncludesNome(t *testing.T) {
	t.Parallel()

	for _, term := range []string{"ACME LTDA", "CODEAGRO"} {
		clause := searchWhereClause(term, "p", "s", "@p1")
		if !strings.Contains(clause, "NOME_FANTASIA") {
			t.Fatalf("expected nome fantasia in clause for %q: %s", term, clause)
		}
		if !strings.Contains(clause, "RAZAO_SOCIAL") {
			t.Fatalf("expected razao social in clause for %q: %s", term, clause)
		}
	}
}
