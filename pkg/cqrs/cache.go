package cqrs

import (
	"context"
	"log"
)

// Cache интерфейс для кеширования значений.
type Cache interface {
	Get(ctx context.Context, key string) (value any, ok bool)
	Set(ctx context.Context, key string, value any) error
}

// CacheQuery middleware для кеширования результатов query-хендлеров.
func CacheQuery[TQuery, TResult any](cache Cache, keyFunc func(TQuery) string, log *log.Logger) QueryMiddleware[TQuery, TResult] {
	return func(next QueryHandler[TQuery, TResult]) QueryHandler[TQuery, TResult] {
		return QueryHandlerFunc[TQuery, TResult](func(ctx context.Context, query TQuery) (TResult, error) {
			key := keyFunc(query)

			if val, ok := cache.Get(ctx, key); ok {
				log.Printf("[cache hit] key=%s", key)
				return val.(TResult), nil
			}

			log.Printf("[cache miss] key=%s", key)
			res, err := next.Handle(ctx, query)
			if err != nil {
				var empty TResult
				return empty, err
			}

			if err := cache.Set(ctx, key, res); err != nil {
				log.Printf("[cache set error] key=%s: %v", key, err)
			}

			return res, nil
		})
	}
}
