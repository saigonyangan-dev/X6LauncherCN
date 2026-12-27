package provider

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestStoreCreatesConfigDir0700(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permission bits are Unix")
	}
	limitsHome(t)
	p := Path()
	dir := filepath.Dir(p)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := Save(Provider{ID: "mode-check", Name: "Mode", Chat: "https://example.com/v1", Key: "sk-mode"}); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o700 {
		t.Fatalf("config dir mode %o, want 0700", st.Mode().Perm())
	}
}
