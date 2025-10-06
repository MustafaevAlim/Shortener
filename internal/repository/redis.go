package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/wb-go/wbf/redis"

	"shortener/internal/model"
)

type Cacher interface {
	Set(ctx context.Context, link model.LinkInRepo) error
	Get(ctx context.Context, link string) (model.LinkInRepo, error)
}

type Cache struct {
	Redis *redis.Client
}

func NewCache(addr, password string, db int) *Cache {
	r := redis.New(addr, password, db)

	return &Cache{Redis: r}
}

func (c *Cache) Set(ctx context.Context, link model.LinkInRepo) error {
	data, err := json.Marshal(link)
	if err != nil {
		return err
	}
	err = c.Redis.SetWithExpiration(ctx, link.ShortLink, data, 3*time.Minute)
	if err != nil {
		return err
	}
	return nil
}

func (c *Cache) Get(ctx context.Context, link string) (model.LinkInRepo, error) {
	data, err := c.Redis.Get(ctx, link)
	if err != nil {
		return model.LinkInRepo{}, err
	}
	var l model.LinkInRepo
	err = json.Unmarshal([]byte(data), &l)
	if err != nil {
		return model.LinkInRepo{}, err
	}
	return l, nil
}
