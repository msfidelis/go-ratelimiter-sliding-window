package redis

import (
	"context"
	"fmt"

	"github.com/go-redis/redis/v8"
)

// Client encapsula a conexão com Redis
type Client struct {
	rdb *redis.Client
}

// NewClient cria uma nova conexão com o Redis
func NewClient(addr string) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "", // sem senha
		DB:       0,  // database padrão
	})

	// Testa a conexão
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("erro ao conectar ao Redis: %w", err)
	}

	return &Client{rdb: rdb}, nil
}

// GetClient retorna o cliente Redis
func (c *Client) GetClient() *redis.Client {
	return c.rdb
}

// Close fecha a conexão com o Redis
func (c *Client) Close() error {
	return c.rdb.Close()
}
