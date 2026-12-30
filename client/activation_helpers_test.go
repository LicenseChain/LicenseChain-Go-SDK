package client

import "testing"

func TestActivationHelpersRejectEmptyInputs(t *testing.T) {
	c := CreateClient("test-api-key")
	if _, err := c.Activate(" ", "", ""); err == nil {
		t.Fatal("expected empty license key to fail")
	}
	if _, err := c.Deactivate("KEY-1", " ", ""); err == nil {
		t.Fatal("expected empty activation token to fail")
	}
}
