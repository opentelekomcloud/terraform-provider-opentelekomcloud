package ciexistence

import (
	"os"
	"testing"
)

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestCIEnvironmentPositiveControl(t *testing.T) {
	if exists("/home/zuul") {
		t.Fatal("control: failure expected, the test runs and the build pod home exists")
	}
}
