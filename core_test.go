package main

import "testing"

func TestChunkKeepsUTF8(t *testing.T) {
	got := chunk("你好世界", 6)
	if len(got) != 2 || got[0] != "你好" || got[1] != "世界" {
		t.Fatalf("unexpected chunks: %#v", got)
	}
}
func TestCleanANSI(t *testing.T) {
	if got := cleanANSI("\x1b[31mred\x1b[0m"); got != "red" {
		t.Fatalf("%q", got)
	}
}
func TestANSIStreamCleanerHandlesSplitCSIAndOSC(t *testing.T) {
	c := newANSIStreamCleaner()
	if got := c.Filter("before\x1b[3"); got != "before" {
		t.Fatalf("first chunk: %q", got)
	}
	if got := c.Filter("1mred\x1b]0;title"); got != "red" {
		t.Fatalf("second chunk: %q", got)
	}
	if got := c.Filter("\aafter"); got != "after" {
		t.Fatalf("third chunk: %q", got)
	}
}
func TestAllowed(t *testing.T) {
	c := Config{AllowedOpenIDs: []string{"ou_ok"}}
	if !c.Allowed("ou_ok") || c.Allowed("ou_no") {
		t.Fatal("allowlist mismatch")
	}
}
