package tokenize

import (
	"reflect"
	"testing"

	"github.com/buckhx/gobert/tokenize/vocab"
)

func TestWordpieceContinuationMustConsumeInput(t *testing.T) {
	for _, marker := range []string{"#", "##"} {
		wp := NewWordpiece(vocab.New([]string{marker, "a", "##b"}))
		got := wp.Tokenize("ax ab")
		want := []string{"a", DefaultUnknownToken, "a", "##b"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("with %q in vocabulary: got %q, want %q", marker, got, want)
		}
	}
}

func TestWordpieceLiteralHash(t *testing.T) {
	wp := NewWordpiece(vocab.New([]string{"#"}))
	if got := wp.Tokenize("#"); !reflect.DeepEqual(got, []string{"#"}) {
		t.Errorf("got %q, want a single literal #", got)
	}
}
