package pcadreq

import "testing"

func TestDeleteBlockedMessage(t *testing.T) {
	t.Parallel()

	err := NewDeleteBlocked(DeleteBlockedParcelaVinculadaMessage)
	msg, ok := DeleteBlockedMessage(err)
	if !ok {
		t.Fatal("expected blocked error")
	}
	if msg != DeleteBlockedParcelaVinculadaMessage {
		t.Fatalf("message=%q, want %q", msg, DeleteBlockedParcelaVinculadaMessage)
	}
}

func TestDeleteBlockedMessageDefault(t *testing.T) {
	t.Parallel()

	err := NewDeleteBlocked("")
	msg, ok := DeleteBlockedMessage(err)
	if !ok {
		t.Fatal("expected blocked error")
	}
	if msg != DefaultDeleteBlockedMessage {
		t.Fatalf("message=%q, want %q", msg, DefaultDeleteBlockedMessage)
	}
}
