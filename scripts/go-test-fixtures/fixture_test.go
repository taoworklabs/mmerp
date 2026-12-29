//go:build gotestfixture

// Package fixture holds one test per outcome scripts/go-test.mjs must tell apart.
package fixture

import "testing"

func TestPass(t *testing.T) {
	t.Run("sub/with slash", func(*testing.T) {})
}

func TestLeaf(*testing.T) {}

func TestFail(t *testing.T) { t.Fatal("planted failure") }

// More than a pipe holds, so a runner that exits early loses the end.
func TestLongOutput(t *testing.T) {
	for range 200_000 {
		t.Log("a line of planted output")
	}
	t.Fail()
}

func TestSkip(t *testing.T) { t.Skip("planted skip") }

func TestSubtestsSkip(t *testing.T) {
	t.Run("a", func(t *testing.T) { t.Skip("planted skip") })
	t.Run("b", func(t *testing.T) { t.Skip("planted skip") })
}

func TestSubtestsMixed(t *testing.T) {
	t.Run("a", func(t *testing.T) { t.Skip("planted skip") })
	t.Run("b", func(*testing.T) {})
}

func TestPanic(*testing.T) { panic("planted panic") }
