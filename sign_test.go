package jinghui

import "testing"

func TestSignMatchesDocExample(t *testing.T) {
	got := Sign("luck", "jsiwas")
	want := "dcb137e5e0afab65f0086b16fc77433183a85629ea3f8eedb5029ff4fd966a66"
	if got != want {
		t.Fatalf("sign=%s want %s", got, want)
	}
}

func TestNewClientMissingCredential(t *testing.T) {
	if _, err := NewClient("", "s", "u"); err != ErrMissingCredential {
		t.Fatalf("got %v", err)
	}
	if _, err := NewClient("c", "", "u"); err != ErrMissingCredential {
		t.Fatalf("got %v", err)
	}
	if _, err := NewClient("c", "s", ""); err != ErrMissingCredential {
		t.Fatalf("got %v", err)
	}
}
