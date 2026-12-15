package pokeapi

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestAddThenGet(t *testing.T) {
	c := NewCache(50 * time.Millisecond)
	defer c.Close()

	if _, ok := c.Get("missing"); ok {
		t.Fatal("expected miss for unknown key")
	}

	c.Add("k", []byte("v"))
	got, ok := c.Get("k")
	if !ok || string(got) != "v" {
		t.Fatalf("Get = %q, %v; want \"v\", true", got, ok)
	}
}

func TestEntryExpires(t *testing.T) {
	c := NewCache(30 * time.Millisecond)
	defer c.Close()

	c.Add("k", []byte("v"))
	time.Sleep(100 * time.Millisecond)

	if got, ok := c.Get("k"); ok {
		t.Fatalf("Get = %q, true; want miss after TTL", got)
	}
}

func TestExpiredEntryNotServedBeforeReap(t *testing.T) {
	// Long interval so the reaper never ticks; Get must still not serve it.
	c := NewCache(time.Hour)
	defer c.Close()

	c.Add("k", []byte("v"))
	// Fake an old entry by writing through the unexported map.
	c.mu.Lock()
	e := c.data["k"]
	e.createdAt = time.Now().Add(-2 * time.Hour)
	c.data["k"] = e
	c.mu.Unlock()

	if got, ok := c.Get("k"); ok {
		t.Fatalf("Get = %q, true; want miss for stale entry", got)
	}
}

func TestAddCopiesInput(t *testing.T) {
	c := NewCache(time.Hour)
	defer c.Close()

	buf := []byte("v")
	c.Add("k", buf)
	buf[0] = 'X'

	got, _ := c.Get("k")
	if string(got) != "v" {
		t.Fatalf("cache aliased caller buffer: got %q", got)
	}
}

func TestGetCopiesOutput(t *testing.T) {
	c := NewCache(time.Hour)
	defer c.Close()

	c.Add("k", []byte("v"))
	got, _ := c.Get("k")
	got[0] = 'X'

	again, _ := c.Get("k")
	if string(again) != "v" {
		t.Fatalf("caller mutated cache via Get: got %q", again)
	}
}

func TestReaperDeletes(t *testing.T) {
	c := NewCache(20 * time.Millisecond)
	defer c.Close()

	c.Add("k", []byte("v"))
	time.Sleep(80 * time.Millisecond) // let the reaper tick a few times

	c.mu.RLock()
	_, present := c.data["k"]
	c.mu.RUnlock()
	if present {
		t.Fatal("reaper did not delete the expired entry")
	}
}

// Run with -race: exercises concurrent readers, writers, and the reaper.
func TestConcurrentAccess(t *testing.T) {
	c := NewCache(10 * time.Millisecond)
	defer c.Close()

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			key := fmt.Sprintf("k%d", i%4) // deliberate key collisions
			for range 200 {
				c.Add(key, []byte("value"))
				if got, ok := c.Get(key); ok && string(got) != "value" {
					t.Errorf("Get(%q) = %q; want \"value\"", key, got)
					return
				}
			}
		}()
	}
	wg.Wait()
}
