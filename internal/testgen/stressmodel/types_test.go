package stressmodel

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func TestLocalizedStringRoundTripSingle(t *testing.T) {
	in := NewLocalizedSingle("hello")
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal localized single: %v", err)
	}
	if string(raw) != `"hello"` {
		t.Fatalf("unexpected localized single bytes: %s", string(raw))
	}

	var out LocalizedString
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal localized single: %v", err)
	}
	if !out.IsSingle() || out.Single() != "hello" {
		t.Fatalf("unexpected localized single value: %+v", out)
	}
}

func TestLocalizedStringRoundTripMap(t *testing.T) {
	in := NewLocalizedMap(map[string]string{
		"en": "hello",
		"es": "hola",
	})
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal localized map: %v", err)
	}

	var out LocalizedString
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal localized map: %v", err)
	}
	if out.IsSingle() {
		t.Fatalf("expected map-form localized string")
	}
	if !reflect.DeepEqual(out.Table(), map[string]string{"en": "hello", "es": "hola"}) {
		t.Fatalf("unexpected localized map value: %+v", out.Table())
	}
}

func TestLocalizedStringRejectsInvalidType(t *testing.T) {
	var out LocalizedString
	err := json.Unmarshal([]byte(`123`), &out)
	if err == nil {
		t.Fatalf("expected type error")
	}
}

func TestCredentialRoundTripPassword(t *testing.T) {
	in := NewPasswordCredential("user", "secret")
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal credential: %v", err)
	}

	var out Credential
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal credential: %v", err)
	}
	if out.Kind != CredentialPassword {
		t.Fatalf("unexpected credential kind: %q", out.Kind)
	}
	if out.Password == nil || out.Password.Username != "user" {
		t.Fatalf("unexpected password credential: %+v", out.Password)
	}
	if out.OAuth != nil {
		t.Fatalf("oauth branch should be nil")
	}
}

func TestCredentialRoundTripOAuth(t *testing.T) {
	in := NewOAuthCredential("github", "acc", "ref", []string{"repo", "user"})
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal credential: %v", err)
	}

	var out Credential
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal credential: %v", err)
	}
	if out.Kind != CredentialOAuth {
		t.Fatalf("unexpected credential kind: %q", out.Kind)
	}
	if out.OAuth == nil || out.OAuth.Provider != "github" {
		t.Fatalf("unexpected oauth credential: %+v", out.OAuth)
	}
	if out.Password != nil {
		t.Fatalf("password branch should be nil")
	}
}

func TestCredentialUnknownType(t *testing.T) {
	var out Credential
	err := json.Unmarshal([]byte(`{"type":"apikey","token":"t"}`), &out)
	if err == nil {
		t.Fatalf("expected unknown credential type error")
	}
	if !errors.Is(err, ErrUnknownCredentialType) {
		t.Fatalf("expected ErrUnknownCredentialType, got %v", err)
	}
}

func TestURLUnmarshalValidation(t *testing.T) {
	var out URL
	if err := json.Unmarshal([]byte(`"https://example.com/path"`), &out); err != nil {
		t.Fatalf("unexpected valid URL error: %v", err)
	}
	if string(out) != "https://example.com/path" {
		t.Fatalf("unexpected URL value: %q", out)
	}
	if err := json.Unmarshal([]byte(`"::not-a-url::"`), &out); err == nil {
		t.Fatalf("expected URL validation error")
	}
}

func TestIPUnmarshalValidation(t *testing.T) {
	var out IP
	if err := json.Unmarshal([]byte(`"192.168.1.10"`), &out); err != nil {
		t.Fatalf("unexpected valid IP error: %v", err)
	}
	if string(out) != "192.168.1.10" {
		t.Fatalf("unexpected IP value: %q", out)
	}
	if err := json.Unmarshal([]byte(`"999.0.0.1"`), &out); err == nil {
		t.Fatalf("expected IP validation error")
	}
}
