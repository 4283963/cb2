package storage

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"drone-avoidance-gateway/internal/config"
)

type RedisClient struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisClient(cfg *config.RedisConfig) (*RedisClient, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	return &RedisClient{
		client: rdb,
		ctx:    ctx,
	}, nil
}

func (r *RedisClient) AddDroneLocation(droneID string, lat, lon float64) error {
	key := "drones:locations"
	return r.client.GeoAdd(r.ctx, key, &redis.GeoLocation{
		Name:      droneID,
		Longitude: lon,
		Latitude:  lat,
	}).Err()
}

func (r *RedisClient) GetNearbyDrones(lat, lon, radius float64) ([]redis.GeoLocation, error) {
	key := "drones:locations"
	return r.client.GeoRadius(r.ctx, key, lon, lat, &redis.GeoRadiusQuery{
		Radius:      radius,
		Unit:        "m",
		WithCoord:   true,
		WithDist:    true,
	}).Result()
}

func (r *RedisClient) RemoveDrone(droneID string) error {
	key := "drones:locations"
	return r.client.ZRem(r.ctx, key, droneID).Err()
}

func (r *RedisClient) Close() error {
	return r.client.Close()
}

func (r *RedisClient) Client() *redis.Client {
	return r.client
}

func (r *RedisClient) Ctx() context.Context {
	return r.ctx
}
