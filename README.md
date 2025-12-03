# Rate Limiter Distribuído com Redis

POC de implementação de rate limiter distribuído usando Redis e Go com algoritmo de **Sliding Window**.

Este projeto didático implementa um **Rate Limiter Distribuído** utilizando Redis como backend de armazenamento. O objetivo é controlar o número de requisições permitidas em uma janela de tempo específica, garantindo que aplicações distribuídas compartilhem o mesmo limite de taxa.

---

## Como Funciona?

### Algoritmo: Sliding Window 

O algoritmo utiliza uma **sliding window** que se move continuamente ao longo do tempo, ao invés de janelas fixas que resetam em intervalos específicos.

A janela deslizante sempre olha para trás exatamente 1 segundo a partir do momento atual, proporcionando controle mais preciso.

```mermaid
graph LR
    A[Requisição Chega] --> B{Limpar<br/>requisições antigas}
    B --> C{Contar requisições<br/>na janela}
    C --> D{count =< limit?}
    D -->|Sim| E[✅ ACEITA<br/>Adiciona item ao Redis]
    D -->|Não| F[🚫 REJEITADA<br/>Too Many Requests]
    E --> G[Retorna true]
    F --> H[Retorna false]
```

### Fluxo Detalhado

```mermaid
sequenceDiagram
    participant App as Aplicação
    participant RL as Rate Limiter
    participant Redis as Redis (ZSET)

    App->>RL: Allow(key)
    RL->>RL: now = timestamp atual
    RL->>RL: windowStart = now - 1s
    
    RL->>Redis: ZRemRangeByScore(0, windowStart)
    Note over Redis: Remove requisições<br/>com mais de 1 segundo
    
    RL->>Redis: ZCard(key)
    Redis-->>RL: count = 8
    
    RL->>RL: 8 < 10? Sim!
    
    RL->>Redis: ZAdd(key, timestamp, timestamp)
    Note over Redis: Adiciona nova requisição
    
    RL->>Redis: Expire(key, 2s)
    Note over Redis: Define TTL de 2s
    
    RL-->>App: true (ACEITA)
```

---

## Visualização da Sliding Window


### Cenário 1: Requisições Espaçadas

```mermaid
gantt
    title Janela de 1 segundo deslizando ao longo do tempo
    dateFormat X
    axisFormat %L

    section t=0.0s
    Req 1-10 (ACEITAS): 0, 1000
    
    section t=0.5s
    Janela [0.0s-0.5s]: crit, 0, 500
    10 reqs na janela: crit, 0, 500
    Req 11 (REJEITADA): crit, 500, 501
    
    section t=1.0s
    Janela [0.0s-1.0s]: done, 0, 1000
    Reqs antigas saem: done, 0, 1000
    Req N (ACEITA): active, 1000, 1001
```

### Cenário 2: Como a Janela se Move

```mermaid
graph TD
    subgraph "t = 0.0s"
    A1[Requisições: 1,2,3,4,5,6,7,8,9,10]
    A2[Janela: últimos 1s]
    A3[Count: 10 ✅]
    end
    
    subgraph "t = 0.5s"
    B1[Requisições: 1,2,3,4,5,6,7,8,9,10]
    B2[Janela: últimos 1s]
    B3[Count: 10 ❌ LIMITE!]
    end
    
    subgraph "t = 1.0s"
    C1[Requisições antigas removidas]
    C2[Nova janela: últimos 1s]
    C3[Count: 0 ✅ Renovado!]
    end
    
    A3 --> B3
    B3 --> C3
```

---

## Arquitetura

```mermaid
flowchart TB
    subgraph "Aplicação"
        Main[main.go<br/>10.000 requisições]
        RL[Rate Limiter<br/>maxRequests: 10<br/>window: 1s]
        RedisClient[Redis Client]
    end
    
    subgraph "Redis"
        ZSET[(ZSET<br/>rate-limiter:test)]
        Data["Score: timestamp<br/>Member: unique_id"]
    end
    
    Main --> RL
    RL --> RedisClient
    RedisClient <-->|Pipeline| ZSET
    ZSET --> Data
    
    style ZSET fill:#ff6b6b
    style RL fill:#51cf66
    style Main fill:#339af0
```

---

## Estrutura de Dados no Redis

### Redis Sorted Set (ZSET)

```mermaid
graph LR
    subgraph "ZSET: rate-limiter:test"
        direction TB
        A["Score: 1701619200000000000<br/>Member: req_1"]
        B["Score: 1701619200100000000<br/>Member: req_2"]
        C["Score: 1701619200200000000<br/>Member: req_3"]
        D["..."]
        E["Score: 1701619200900000000<br/>Member: req_10"]
    end
    
    style A fill:#51cf66
    style B fill:#51cf66
    style C fill:#51cf66
    style E fill:#51cf66
```

```
ZSET: rate-limiter:test
┌─────────────────────────┬─────────────────────────┐
│ Score                   │ Member                  │
├─────────────────────────┼─────────────────────────┤
│ 1701619200000000000     │ 1701619200000000000     │
│ 1701619200100000000     │ 1701619200100000000     │
│ 1701619200200000000     │ 1701619200200000000     │
│ 1701619200300000000     │ 1701619200300000000     │
└─────────────────────────┴─────────────────────────┘
```

**Por que ZSET?**
- Ordenação automática por timestamp
- Remoção eficiente por range (`ZRemRangeByScore`)
- Contagem O(1) (`ZCard`)
- Perfeito para janelas deslizantes

---

## Exemplo de Execução

### Timeline de Requisições

```mermaid
timeline
    title Processamento de 10.000 Requisições
    
    section Segundo 0
        Req 1-10 : ACEITAS
        Req 11-100 : REJEITADAS
    
    section Segundo 1
        Janela renova : Reqs antigas saem
        Req 101-110 : ACEITAS
        Req 111-200 : REJEITADAS
    
    section Segundo 2
        Janela renova : Reqs antigas saem
        Req 201-210 : ACEITAS
        Req 211-300 : REJEITADAS
```


### Por que usar nanosegundos?

```go
now := time.Now().UnixNano()
```

- **Precisão**: Evita colisões em requisições simultâneas
- **Granularidade**: Permite identificar ordem exata de requisições
- **Único**: Timestamp em nanosegundos é único para cada requisição

**Comparação:**
```
Segundos:      1701619200
Milissegundos: 1701619200000
Nanosegundos:  1701619200000000000 # Maior Precisão
```

### Estatísticas Esperadas

Para 10.000 requisições com delay de 10ms:
- **Tempo total:** ~100 segundos
- **Aceitas:** ~1000 requisições (10 req/s × 100s)
- **Rejeitadas:** ~9000 requisições
- **Taxa de aceitação:** ~10%

---

## Como Executar

### 1. Inicie o Redis

```bash
docker-compose up redis -d
```

### 2. Execute a aplicação

```bash
cd app
go run main.go
```

### 3. Saída Esperada

```
Conectado ao Redis com sucesso!

🚀 Iniciando teste com 10.000 requisições
📊 Rate Limit: 10 requisições/segundo

✅ Requisição 1: ACEITA (aceitas: 1)
✅ Requisição 2: ACEITA (aceitas: 2)
...
✅ Requisição 10: ACEITA (aceitas: 10)
🚫 Requisição 11: TOO MANY REQUESTS (rejeitadas: 1)

⏰ Segundo 1 - Renovando rate limit...
✅ Requisição 101: ACEITA (aceitas: 11)

============================================================
📈 ESTATÍSTICAS FINAIS
============================================================
Total de requisições:     10.000
✅ Aceitas:              1000 (10.00%)
🚫 Rejeitadas:           9000 (90.00%)
⏱️  Tempo total:          100.5s
⚡ Taxa média:           99.50 req/s
============================================================
```

---


## Configuração

Ajuste o rate limit em `app/main.go`:

```go
client, err := redisClient.NewClient("redis:6379")
if err != nil {
log.Fatalf("Erro ao conectar ao Redis: %v", err)
}
defer client.Close()
```


```go
limiter := ratelimit.NewLimiter(
    client.GetClient(), // Client do Redis
    10,            // Número de requisições aceita dentro da janela
    1*time.Second, // Janela de tempo 
)
```

**Exemplos:**
- `10, 1*time.Second` → 10 req/s
- `100, 1*time.Minute` → 100 req/min
- `1000, 1*time.Hour` → 1000 req/hora

---

## Conceitos-Chave

### 1. Sliding Window vs Fixed Window

```mermaid
graph TB
    subgraph "Fixed Window"
        F1["Segundo 0: 10 reqs"]
        F2["Segundo 1: 10 reqs"]
        F3["Problema: 20 reqs entre 0.9s-1.1s"]
    end
    
    subgraph "Sliding Window"
        S1["Sempre olha 1s para trás"]
        S2["Janela se move continuamente"]
        S3["Controle mais preciso"]
    end
    
    style S3 fill:#51cf66
    style F3 fill:#ff6b6b
```

### 2. Atomicidade com Pipeline

```mermaid
sequenceDiagram
    participant App
    participant Redis
    
    Note over App,Redis: Pipeline 1: Verificação
    App->>Redis: ZRemRangeByScore
    App->>Redis: ZCard
    App->>Redis: EXEC
    Redis-->>App: [ok, count=8]
    
    Note over App,Redis: Pipeline 2: Adição
    App->>Redis: ZAdd
    App->>Redis: Expire
    App->>Redis: EXEC
    Redis-->>App: [ok, ok]
```

**Vantagem:** Reduz latência de ~4ms para ~2ms!

---

##  Tecnologias

- **Go 1.25+** - Linguagem de programação
- **Redis 7.4** - Armazenamento distribuído
- **go-redis/redis/v8** - Cliente Redis para Go
- **Docker Compose** - Orquestração de containers

