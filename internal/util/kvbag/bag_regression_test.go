package kvbag

import "testing"

// TestNilBagSafeAccess is a regression test for the panic on Set/Get against a
// freshly constructed Bag whose underlying map was never initialized.
//
// Convention: a Bag created via New() (or directly via &Bag{}) must be safe to
// read from and write to without any extra setup; accessing an uninitialized
// map must never panic.
func TestNilBagSafeAccess(t *testing.T) {
	t.Run("zero value Bag", func(t *testing.T) {
		var b Bag // zero value, m is nil

		// Get/Len on a nil map must be safe and report empty.
		if _, ok := b.Get("missing"); ok {
			t.Fatalf("Get on nil map returned ok=true")
		}
		if b.Len() != 0 {
			t.Fatalf("Len on nil map = %d, want 0", b.Len())
		}

		// Set must lazily initialize and must not panic.
		b.Set("k1", "v1")
		b.Set("k2", "v2")

		if got, ok := b.Get("k1"); !ok || got != "v1" {
			t.Fatalf("Get(k1)=%q ok=%v, want v1 true", got, ok)
		}
		if b.Len() != 2 {
			t.Fatalf("Len = %d, want 2", b.Len())
		}
	})

	t.Run("New Bag then Set", func(t *testing.T) {
		b := New()
		b.Set("only", "one")
		if got, ok := b.Get("only"); !ok || got != "one" {
			t.Fatalf("Get(only)=%q ok=%v, want one true", got, ok)
		}
	})

	t.Run("nil receiver Get and Len", func(t *testing.T) {
		var b *Bag // nil pointer
		if _, ok := b.Get("anything"); ok {
			t.Fatalf("Get on nil receiver returned ok=true")
		}
		if b.Len() != 0 {
			t.Fatalf("Len on nil receiver = %d, want 0", b.Len())
		}
	})
}
