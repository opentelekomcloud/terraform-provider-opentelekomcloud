package ciexistence

import (
	"os"
	"testing"
)

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestCIEnvironmentControl(t *testing.T) {
	if !exists("/home/zuul") {
		t.Fatal("control: expected build pod home is missing")
	}
	if exists("/etc/zuul-ssh-keys/does-not-exist") {
		t.Fatal("control: made-up path exists")
	}
}
