package main

import (
	"os"
	"strings"
	"testing"
)

func TestReleaseDocsDescribeDomesticUpdatesAndUnsignedWindows(t *testing.T) {
	files := []string{"README.md", "README.en.md", "FORK.md", ".github/workflows/relay-release.yml"}
	for _, name := range files {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if strings.Contains(s, "does not check an international update feed") || strings.Contains(s, "不读取国际站的更新清单") || strings.Contains(s, "does not read the international update manifest") {
			t.Errorf("%s still says the domestic feed is unset", name)
		}
		if strings.Contains(s, "Installed copies from v0.1.24d on update themselves in the app.") {
			t.Errorf("%s still claims in-app updates without naming the signed domestic feed", name)
		}
	}
	readme, _ := os.ReadFile("README.en.md")
	if !strings.Contains(string(readme), "SHA256SUMS.txt") || !strings.Contains(strings.ToLower(string(readme)), "smartscreen") {
		t.Fatal("README.en.md does not explain unsigned Windows binaries and SHA-256 verification")
	}
	notes, _ := os.ReadFile(".github/workflows/relay-release.yml")
	if !strings.Contains(string(notes), "SHA256SUMS.txt") || !strings.Contains(string(notes), "relay-release/relay/update.json") {
		t.Fatal("relay-release.yml notes omit SHA-256 verification or the domestic manifest URL")
	}
}
