package lrucache

import "testing"

func TestInvalidationDuringLoad(t *testing.T) {
	cache, err := NewLRUCache[string](2)
	if err != nil {
		t.Fatal(err)
	}

	for _, invalidate := range []func(){func() { cache.Delete("doc") }, cache.Reset} {
		_, generation := cache.GetWithGeneration("doc")
		invalidate()
		cache.PutIfCurrent("doc", "stale", generation)
		if cache.Get("doc") != nil {
			t.Fatal("invalidated load repopulated cache")
		}

		_, generation = cache.GetWithGeneration("doc")
		cache.PutIfCurrent("doc", "current", generation)
		if cache.Get("doc") != "current" {
			t.Fatal("fresh load was lost")
		}
	}
}
