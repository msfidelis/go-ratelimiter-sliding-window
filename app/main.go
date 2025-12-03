package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"ratelimit/pkg/ratelimit"
	redisClient "ratelimit/pkg/redis"
)

func main() {
	// Conecta ao Redis
	client, err := redisClient.NewClient("redis:6379")
	if err != nil {
		log.Fatalf("Erro ao conectar ao Redis: %v", err)
	}
	defer client.Close()

	fmt.Println("Conectado ao Redis com sucesso!")
	fmt.Println("")

	// Cria o rate limiter: 10 requisições por segundo
	limiter := ratelimit.NewLimiter(
		client.GetClient(),
		100,           // 10 requisições
		1*time.Second, // por segundo
	)

	ctx := context.Background()
	key := "rate-limiter-key"

	// Reseta o contador antes de começar
	if err := limiter.Reset(ctx, key); err != nil {
		log.Fatalf("Erro ao resetar rate limiter: %v", err)
	}

	fmt.Println("🚀 Iniciando teste com 10.000 requisições")
	fmt.Println("📊 Rate Limit: 10 requisições/segundo")
	fmt.Println("")

	accepted := 0
	rejected := 0
	startTime := time.Now()

	// Loop de 10.000 eventos
	for i := 1; i <= 600000; i++ {
		allowed, err := limiter.Allow(ctx, key)
		if err != nil {
			log.Printf("Erro na requisição %d: %v", i, err)
			continue
		}

		if allowed {
			accepted++
			// fmt.Printf("✅ Requisição %d: ACEITA (aceitas: %d)\n", i, accepted)
			// if accepted%10 == 0 || i <= 50 {
			// 	fmt.Printf("✅ Requisição %d: ACEITA (aceitas: %d)\n", i, accepted)
			// }
		} else {
			rejected++
			// if rejected%100 == 0 {
			// 	fmt.Printf("🚫 Requisição %d: TOO MANY REQUESTS (rejeitadas: %d)\n", i, rejected)
			// }
		}
	}

	duration := time.Since(startTime)

	// Estatísticas finais
	fmt.Println("")
	fmt.Println("============================================================")
	fmt.Println("ESTATÍSTICAS FINAIS")
	fmt.Println("============================================================")
	fmt.Printf("Total de requisições:     10.000\n")
	fmt.Printf("Aceitas:              %d (%.2f%%)\n", accepted, float64(accepted)/100)
	fmt.Printf("Rejeitadas:           %d (%.2f%%)\n", rejected, float64(rejected)/100)
	fmt.Printf("Tempo total:          %v\n", duration)
	fmt.Printf("Taxa média:           %.2f req/s\n", 10000/duration.Seconds())
	fmt.Println("============================================================")
}
