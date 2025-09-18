package cache_refresh_trigger

import "context"

type ICacheRefreshTrigger interface {
	TriggerCacheRefresh(ctx context.Context, collectionName string) error
}

var (
	localCacheRefreshTrigger ICacheRefreshTrigger
)

func InitCacheRefreshTrigger(cacheRefreshTrigger ICacheRefreshTrigger) {
	localCacheRefreshTrigger = cacheRefreshTrigger
}

func CacheRefreshTrigger() ICacheRefreshTrigger {
	if localCacheRefreshTrigger == nil {
		panic("CacheRefreshTrigger not initialized")
	}
	return localCacheRefreshTrigger
}
