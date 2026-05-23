package sharedresponses

import "testing"

func TestNewSuccessResponse(t *testing.T) {
	data := map[string]string{"message": "ok"}
	resp := NewSuccessResponse(data)

	if !resp.Success {
		t.Fatal("expected Success true")
	}
	if resp.Error != "" {
		t.Fatalf("expected Error empty, got %q", resp.Error)
	}
	if resp.Data == nil {
		t.Fatal("expected Data not nil")
	}
}

func TestNewErrorResponse(t *testing.T) {
	msg := "error occurred"
	resp := NewErrorResponse(msg)

	if resp.Success {
		t.Fatal("expected Success false")
	}
	if resp.Error != msg {
		t.Fatalf("expected Error %q, got %q", msg, resp.Error)
	}
	if resp.Data != nil {
		t.Fatalf("expected Data nil, got %#v", resp.Data)
	}
}
