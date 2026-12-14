package goodcang

import (
	"testing"
)

func TestNewClientMissingCredential(t *testing.T) {
	if _, err := NewClient("", "key"); err != ErrMissingCredential {
		t.Fatalf("want ErrMissingCredential, got %v", err)
	}
	if _, err := NewClient("token", ""); err != ErrMissingCredential {
		t.Fatalf("want ErrMissingCredential, got %v", err)
	}
}

func TestNewClientDefaults(t *testing.T) {
	c, err := NewClient("token", "key")
	if err != nil {
		t.Fatal(err)
	}
	if c.baseURL != BaseURLProd {
		t.Fatalf("baseURL: got %q", c.baseURL)
	}
	if c.httpClient == nil || c.httpClient.Transport == nil {
		t.Fatal("expected retry transport")
	}
}

func TestWithBaseURLSandbox(t *testing.T) {
	c, err := NewClient("token", "key", WithBaseURL(BaseURLSandbox))
	if err != nil {
		t.Fatal(err)
	}
	if c.baseURL != BaseURLSandbox {
		t.Fatalf("got %q", c.baseURL)
	}
}
