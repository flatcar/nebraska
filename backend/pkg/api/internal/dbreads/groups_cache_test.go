package dbreads

import (
	"testing"
	"time"
)

func TestPruneExpiredGroupVersionCount(t *testing.T) {
	cachedGroupVersionCountLock.Lock()
	defer cachedGroupVersionCountLock.Unlock()

	previous := cachedGroupVersionCount
	previousSweep := cachedGroupVersionCountLastSweep
	cachedGroupVersionCountLastSweep = time.Time{}
	t.Cleanup(func() {
		cachedGroupVersionCountLock.Lock()
		cachedGroupVersionCount = previous
		cachedGroupVersionCountLastSweep = previousSweep
		cachedGroupVersionCountLock.Unlock()
	})

	expired := groupDurationCacheKey{GroupID: "deleted-group", Duration: "1d"}
	fresh := groupDurationCacheKey{GroupID: "live-group", Duration: "1d"}
	now := time.Now()
	cachedGroupVersionCount = map[groupDurationCacheKey]groupVersionCountCache{
		expired: {storedAt: now.Add(-2 * CachedGroupVersionCountLifespan)},
		fresh:   {storedAt: now},
	}

	pruneExpiredGroupVersionCountLocked(now)

	if _, ok := cachedGroupVersionCount[expired]; ok {
		t.Fatal("expired group timeline was kept in the cache")
	}
	if _, ok := cachedGroupVersionCount[fresh]; !ok {
		t.Fatal("fresh group timeline was removed from the cache")
	}
}

func TestPruneExpiredGroupVersionCountSkipsARecentSweep(t *testing.T) {
	cachedGroupVersionCountLock.Lock()
	defer cachedGroupVersionCountLock.Unlock()

	previous := cachedGroupVersionCount
	previousSweep := cachedGroupVersionCountLastSweep
	t.Cleanup(func() {
		cachedGroupVersionCountLock.Lock()
		cachedGroupVersionCount = previous
		cachedGroupVersionCountLastSweep = previousSweep
		cachedGroupVersionCountLock.Unlock()
	})

	expired := groupDurationCacheKey{GroupID: "deleted-group", Duration: "7d"}
	now := time.Now()
	cachedGroupVersionCount = map[groupDurationCacheKey]groupVersionCountCache{
		expired: {storedAt: now.Add(-2 * CachedGroupVersionCountLifespan)},
	}
	cachedGroupVersionCountLastSweep = now

	pruneExpiredGroupVersionCountLocked(now)
	if _, ok := cachedGroupVersionCount[expired]; !ok {
		t.Fatal("expired group timeline was removed before the next sweep interval")
	}

	cachedGroupVersionCountLastSweep = now.Add(-CachedGroupVersionCountLifespan)
	pruneExpiredGroupVersionCountLocked(now)
	if _, ok := cachedGroupVersionCount[expired]; ok {
		t.Fatal("expired group timeline was kept after the sweep interval")
	}
}
