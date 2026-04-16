package cache

import (
	"assignment2/database"
	"assignment2/structs"
	"context"
	"log"
	"time"
)

func SetCache(ctx context.Context, key string, data interface{}, expiration time.Duration) error {
	log.Println("Creating cache...")

	client, err := database.GetFirebaseClient()
	if err != nil {
		return err
	}

	now := time.Now()

	ent := structs.CacheEntry{
		Key:       key,
		Data:      data,
		CreatedAt: now,
		ExpiresAt: now.Add(expiration),
	}

	_, err = client.Collection("cache").Doc(ent.Key).Set(ctx, ent)
	if err != nil {
		return err
	}

	log.Println("Created cache with key:", key)
	return nil
}
