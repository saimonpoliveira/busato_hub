package spessoas

import (
	"strings"
	"testing"
)

func TestListWhereClauseIncludesAdiantamentoExists(t *testing.T) {
	t.Parallel()

	clause := listWhereClause("", true)
	if !strings.Contains(clause, "FPAGREC.ST_ADIANTAMENTO = '1'") {
		t.Fatalf("expected adiantamento filter in clause: %s", clause)
	}
	if !strings.Contains(clause, "FPAGREC.PES_CODIGO = SPESSOAS.PES_CODIGO") {
		t.Fatalf("expected pessoa join in clause: %s", clause)
	}
}

func TestListWhereClauseWithoutAdiantamento(t *testing.T) {
	t.Parallel()

	if clause := listWhereClause("", false); clause != "" {
		t.Fatalf("expected empty clause, got: %s", clause)
	}
}

func TestListWhereClauseCombinesSearchAndAdiantamento(t *testing.T) {
	t.Parallel()

	clause := listWhereClause("ACME", true)
	if !strings.Contains(clause, "NOME_FANTASIA") {
		t.Fatalf("expected search in clause: %s", clause)
	}
	if !strings.Contains(clause, "AND") {
		t.Fatalf("expected AND between filters: %s", clause)
	}
}

func TestGetWhereClauseIncludesAdiantamento(t *testing.T) {
	t.Parallel()

	clause := getWhereClause(true)
	if !strings.Contains(clause, "PES_CODIGO = @p1") {
		t.Fatalf("expected primary key filter: %s", clause)
	}
	if !strings.Contains(clause, "FPAGREC.ST_ADIANTAMENTO = '1'") {
		t.Fatalf("expected adiantamento filter: %s", clause)
	}
}

func TestParseComAdiantamento(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"1", "true", "TRUE", " sim "} {
		if !parseComAdiantamento(value) {
			t.Fatalf("expected true for %q", value)
		}
	}

	for _, value := range []string{"", "0", "false", "nao"} {
		if parseComAdiantamento(value) {
			t.Fatalf("expected false for %q", value)
		}
	}
}
