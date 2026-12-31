package jinghui

import (
	"strings"
	"testing"
)

func TestInjectBodyKeepsLargeNumbers(t *testing.T) {
	c, err := NewClient("luck", "jsiwas", "uk")
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.injectBody([]byte(`{"id":1234567890123456789}`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"id":1234567890123456789`) {
		t.Fatalf("body = %s", out)
	}
}
