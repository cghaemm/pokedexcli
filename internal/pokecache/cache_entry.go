package pokecache

import (
	"time"
)

type cacheEntry struct {
	createdAt		time.Time
	val				[]byte
}

func CreateCacheEntry(val []byte) cacheEntry {
	return cacheEntry {
		createdAt: time.Now(),
		val: val,
	}
}

