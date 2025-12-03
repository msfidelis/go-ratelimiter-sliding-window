package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// Limiter representa um rate limiter distribuído usando Redis
type Limiter struct {
	client      *redis.Client
	maxRequests int           // número máximo de requisições
	window      time.Duration // janela de tempo
}

// NewLimiter cria um novo rate limiter
func NewLimiter(client *redis.Client, maxRequests int, window time.Duration) *Limiter {
	return &Limiter{
		client:      client,
		maxRequests: maxRequests,
		window:      window,
	}
}

// Allow verifica se uma requisição pode ser processada
// Usa o algoritmo de sliding window com ZSET do Redis
func (l *Limiter) Allow(ctx context.Context, key string) (bool, error) {
	now := time.Now().UnixNano()
	windowStart := now - l.window.Nanoseconds()

	// fmt.Println(windowStart)

	pipe := l.client.Pipeline()

	// Remove requisições antigas fora da janela de tempo
	pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))

	// Conta o número de requisições atuais na janela (ANTES de adicionar a nova)
	pipe.ZCard(ctx, key)

	// Executa o pipeline para verificar a contagem
	cmds, err := pipe.Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("erro ao executar pipeline Redis: %w", err)
	}

	// Obtém a contagem de requisições (segundo comando no pipeline)
	count := cmds[1].(*redis.IntCmd).Val()

	// Se estiver no limite, rejeita
	if count >= int64(l.maxRequests) {
		return false, nil
	}

	// Adiciona a requisição atual apenas se houver espaço
	pipe2 := l.client.Pipeline()
	pipe2.ZAdd(ctx, key, &redis.Z{
		Score:  float64(now),
		Member: now,
	})
	pipe2.Expire(ctx, key, l.window*2) // Expira em 2x a janela para garantir limpeza

	_, err = pipe2.Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("erro ao adicionar requisição: %w", err)
	}

	return true, nil
}

// Reset limpa o contador para uma chave específica
func (l *Limiter) Reset(ctx context.Context, key string) error {
	return l.client.Del(ctx, key).Err()
}
