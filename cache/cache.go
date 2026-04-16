package cache

import (
	"assignment2/database"
	"assignment2/structs"
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

func GetCache(ctx context.Context, key string) (interface{}, error) {
	client, err := database.GetFirebaseClient()
	if err != nil {
		return nil, err
	}

	doc, err := client.Collection("cache").Doc(key).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, fmt.Errorf("cache miss")
		}
		return nil, err
	}

	var ent structs.CacheEntry
	if err := doc.DataTo(&ent); err != nil {
		return nil, err
	}

	// Check expiration
	if time.Now().After(ent.ExpiresAt) {
		return nil, fmt.Errorf("cache expired")
	}

	return ent.Data, nil
}
