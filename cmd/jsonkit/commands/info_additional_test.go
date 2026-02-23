package commands

import (
	"bytes"
	"os"
	"testing"
)

func TestRunInfoJSONFromStdin(t *testing.T) {
	restoreIn := withPatchedStdin(t, `{"ok":true}`)
	defer restoreIn()
	outBuf, restoreOut := withPatchedStdout(t)

	infoProfile = "strict"
	infoFormat = "json"
	globalColor = "never"

	if err := runInfo(nil, nil); err != nil {
		t.Fatalf("runInfo stdin/json failed: %v", err)
	}
	restoreOut()
	if !bytes.Contains(outBuf.Bytes(), []byte(`"valid": true`)) {
		t.Fatalf("expected JSON info output, got %q", outBuf.String())
	}
}

func TestRunInfoUnknownFormat(t *testing.T) {
	tmp, err := os.CreateTemp("", "jsonkit-info-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(`{"a":1}`); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	infoProfile = "strict"
	infoFormat = "yaml"
	globalColor = "never"

	if err := runInfo(nil, []string{tmp.Name()}); err == nil {
		t.Fatalf("expected unknown format error")
	}
}
