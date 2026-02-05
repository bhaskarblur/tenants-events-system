package pubsub

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// PubSub defines the pub/sub interface
type PubSub interface {
	Publish(ctx context.Context, channel string, message string) error
	Subscribe(ctx context.Context, channel string) *redis.PubSub
}
