package pokecache

import (
    "testing"
    "time"
)

func TestCacheAddGet(t *testing.T) {
	cache := NewCache(time.Second)

	cache.Add("pokemon", []byte("pikachu"))

	value, ok := cache.Get("pokemon")

	if !ok {
		t.Fatal("expected key to exist")
	}

	if string(value) != "pikachu" {
		t.Errorf("expected pikachu, got %s", value)
	}
}


func TestCacheGetMissing(t *testing.T) {
	cache := NewCache(time.Second)

	value, ok := cache.Get("missing")

	if ok {
		t.Fatal("expected key not to exist")
	}

	if value != nil {
		t.Errorf("expected nil, got %v", value)
	}
}

func TestCacheReplace(t *testing.T) {
	cache := NewCache(time.Second)

	cache.Add("pokemon", []byte("pikachu"))
	cache.Add("pokemon", []byte("charizard"))

	value, ok := cache.Get("pokemon")

	if !ok {
		t.Fatal("expected key to exist")
	}

	if string(value) != "charizard" {
		t.Errorf("expected charizard, got %s", value)
	}
}

func TestCacheMultipleKeys(t *testing.T) {
	cache := NewCache(time.Second)

	cache.Add("pokemon1", []byte("pikachu"))
	cache.Add("pokemon2", []byte("charizard"))

	value1, _ := cache.Get("pokemon1")
	value2, _ := cache.Get("pokemon2")

	if string(value1) != "pikachu" {
		t.Errorf("expected pikachu, got %s", value1)
	}

	if string(value2) != "charizard" {
		t.Errorf("expected charizard, got %s", value2)
	}
}

func TestCacheFreshEntry(t *testing.T) {
	cache := NewCache(50 * time.Millisecond)

	cache.Add("pokemon", []byte("pikachu"))

	time.Sleep(25 * time.Millisecond)

	value, ok := cache.Get("pokemon")

	if !ok {
		t.Fatal("expected fresh entry to exist")
	}

	if string(value) != "pikachu" {
		t.Errorf("expected pikachu, got %s", value)
	}
}

func TestCacheReap(t *testing.T) {
	cache := NewCache(50 * time.Millisecond)

	cache.Add("pokemon", []byte("pikachu"))

	time.Sleep(150 * time.Millisecond)

	_, ok := cache.Get("pokemon")

	if ok {
		t.Fatal("expected expired entry to be removed")
	}
}
