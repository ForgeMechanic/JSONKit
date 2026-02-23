package commands

import (
	"bytes"
	"os"
	"testing"
)

func TestValidateCommand_ValidJSON(t *testing.T) {
	tmp, err := os.CreateTemp("", "test*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(`{"name": "alice", "age": 30}`); err != nil {
		t.Fatal(err)
	}
	tmp.Close()

	validateProfile = "auto"
	validateFormat = "text"
	globalQuiet = true

	err = runValidate(nil, []string{tmp.Name()})
	if err != nil {
		t.Errorf("expected no error for valid JSON, got %v", err)
	}
}

func TestValidateCommand_InvalidJSON(t *testing.T) {
	tmp, err := os.CreateTemp("", "test*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(`{"name": "alice",}`); err != nil {
		t.Fatal(err)
	}
	tmp.Close()

	validateProfile = "strict"
	validateFormat = "text"
	globalQuiet = false
	globalColor = "never"

	err = runValidate(nil, []string{tmp.Name()})
	if err == nil {
		t.Errorf("expected an error for invalid strict JSON, got nil")
	}
}

func TestValidateCommand_JSONC(t *testing.T) {
	tmp, err := os.CreateTemp("", "test*.jsonc")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(`{"name": "alice" /* comment */, "age": 30}`); err != nil {
		t.Fatal(err)
	}
	tmp.Close()

	validateProfile = "auto"
	validateFormat = "text"
	globalQuiet = true
	globalColor = "never"

	err = runValidate(nil, []string{tmp.Name()})
	if err != nil {
		t.Errorf("expected no error for valid JSONC, got %v", err)
	}
}

func TestValidateCommand_JSONOutput(t *testing.T) {
	tmp, err := os.CreateTemp("", "test*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(`{"ok": true}`); err != nil {
		t.Fatal(err)
	}
	tmp.Close()

	validateProfile = "strict"
	validateFormat = "json"
	globalQuiet = false
	globalColor = "never"

	// Capture output by redirecting stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err = runValidate(nil, []string{tmp.Name()})

	w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !bytes.Contains(buf.Bytes(), []byte(`"valid"`)) {
		t.Errorf("expected JSON output with 'valid' field, got: %s", output)
	}
}

func TestValidateCommand_JSONOutput_InvalidExits1(t *testing.T) {
	tmp, err := os.CreateTemp("", "test*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(`{"bad":}`); err != nil {
		t.Fatal(err)
	}
	tmp.Close()

	validateProfile = "strict"
	validateFormat = "json"
	globalQuiet = false
	globalColor = "never"

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err = runValidate(nil, []string{tmp.Name()})

	w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	buf.ReadFrom(r)

	if err == nil {
		t.Errorf("expected an error exit for invalid JSON with --format json, got nil")
	}
	if !bytes.Contains(buf.Bytes(), []byte(`"valid": false`)) {
		t.Errorf("expected JSON output with 'valid: false', got: %s", buf.String())
	}
}

func TestFormatCommand_FormatsJSON(t *testing.T) {
	tmp, err := os.CreateTemp("", "test*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(`{"a":1,"b":2}`); err != nil {
		t.Fatal(err)
	}
	tmp.Close()

	formatProfile = "strict"
	formatIndent = 2
	formatWrite = false
	formatCheck = false
	formatStripComments = false
	globalColor = "never"

	// Capture output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err = runFormat(nil, []string{tmp.Name()})

	w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	buf.ReadFrom(r)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("\n")) {
		t.Errorf("expected formatted (pretty) output with newlines, got: %s", buf.String())
	}
}

func TestInfoCommand_TextOutput(t *testing.T) {
	tmp, err := os.CreateTemp("", "test*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(`{"test": [1, 2, 3]}`); err != nil {
		t.Fatal(err)
	}
	tmp.Close()

	infoProfile = "auto"
	infoFormat = "text"
	globalColor = "never"

	// Capture output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err = runInfo(nil, []string{tmp.Name()})

	w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	buf.ReadFrom(r)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	output := buf.String()
	if !bytes.Contains(buf.Bytes(), []byte("File:")) {
		t.Errorf("expected 'File:' in info output, got: %s", output)
	}
}
