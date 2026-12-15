package pokeapi

import (
	"bytes"
	"testing"
	"time"
)

var interval = time.Second * 5

func TestCacheAddAndGet(t *testing.T) {
	cache := NewCache(interval)

	expected := []byte("hello")
	cache.Add("solaceon-ruins-2f", expected)

	got, ok := cache.Get("solaceon-ruins-2f")
	if !ok {
		t.Fatal("expected key solaceon-ruins-2f to exist")
	}

	if !bytes.Equal(got, expected) {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestCacheMissingKey(t *testing.T) {
	cache := NewCache(interval)

	got, ok := cache.Get("missing")

	if ok {
		t.Fatal("expected missing key to return ok=false")
	}

	if got != nil {
		t.Fatalf("expected nil value for missing key, got %v", got)
	}
}

func TestCacheReplaceValue(t *testing.T) {
	cache := NewCache(interval)

	cache.Add("solaceon-ruins-2f", []byte("first"))
	cache.Add("solaceon-ruins-2f", []byte("second"))

	got, ok := cache.Get("solaceon-ruins-2f")
	if !ok {
		t.Fatal("expected key solaceon-ruins-2f to exist")
	}

	expected := []byte("second")
	if !bytes.Equal(got, expected) {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestCacheKeepsDifferentKeysSeparate(t *testing.T) {
	cache := NewCache(interval)

	cache.Add("solaceon-ruins-2f", []byte("Eevee"))
	cache.Add("oreburgh-mine-b1f", []byte("Pikachu"))
	cache.Add("great-marsh-area-6", []byte("Bulbasaur"))

	tests := []struct {
		key      string
		expected []byte
	}{
		{"solaceon-ruins-2f", []byte("Eevee")},
		{"oreburgh-mine-b1f", []byte("Pikachu")},
		{"great-marsh-area-6", []byte("Bulbasaur")},
	}

	for _, tt := range tests {
		got, ok := cache.Get(tt.key)

		if !ok {
			t.Fatalf("expected key %s to exist", tt.key)
		}

		if !bytes.Equal(got, tt.expected) {
			t.Fatalf(
				"key %s: expected %q, got %q",
				tt.key,
				tt.expected,
				got,
			)
		}
	}
}
