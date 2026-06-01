package redis

import (
	"context"

	goredis "github.com/redis/go-redis/v9"
)

var ErrNil = goredis.Nil

type Config struct {
	Addr     string
	Password string
	DB       int
}

type Client struct {
	client *goredis.Client
}

func NewClientFromURL(rawURL string) (*Client, error) {
	options, err := goredis.ParseURL(rawURL)
	if err != nil {
		return nil, err
	}

	return &Client{client: goredis.NewClient(options)}, nil
}

func (client *Client) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return client.client.HGetAll(ctx, key).Result()
}

func (client *Client) SMembers(ctx context.Context, key string) ([]string, error) {
	return client.client.SMembers(ctx, key).Result()
}

func (client *Client) LRange(ctx context.Context, key string, start int64, stop int64) ([]string, error) {
	return client.client.LRange(ctx, key, start, stop).Result()
}

func (client *Client) Get(ctx context.Context, key string) (string, error) {
	return client.client.Get(ctx, key).Result()
}

func (client *Client) Close() error {
	return client.client.Close()
}
