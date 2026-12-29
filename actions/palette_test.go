package actions_test

import (
	"strings"
	"testing"

	"app/actions"
)

func TestShuffleAlwaysOffersADifferentCollection(t *testing.T) {
	for _, code := range []string{"00000", "01234", "bcdef", "fffff"} {
		palette, ok := actions.ComposePalette(code)
		if !ok {
			t.Fatalf("expected valid code %s", code)
		}
		next := palette.NextCollection()
		if len(next) != 1 || strings.Contains(code, next) {
			t.Fatalf("unexpected next collection %q for %s", next, code)
		}
	}
}
