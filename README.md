# Order System - Clean Architecture

Sistema de gerenciamento de pedidos implementado em Go seguindo os principios de Clean Architecture. O projeto expoe tres interfaces simultaneas: REST API, gRPC e GraphQL.

## Pre-requisitos

- Docker e Docker Compose
- Go 1.19+
- protoc (para gerar codigo gRPC)
- Wire (para injecao de dependencia)

## Como Executar

### 1. Subir infraestrutura

```bash
docker compose up -d
```

Isso ira iniciar:
- MySQL 5.7 na porta 3306
- RabbitMQ na porta 5672 (management na 15672)

### 2. Configurar variaveis de ambiente

```bash
cp .env.example .env
```

### 3. Executar aplicacao

```bash
go run cmd/ordersystem/main.go cmd/ordersystem/wire_gen.go
```

## Portas dos Servicos

| Servico | Porta |
|---------|-------|
| REST API | 8000 |
| gRPC | 50051 |
| GraphQL | 8080 |
| MySQL | 3306 |
| RabbitMQ | 5672 |
| RabbitMQ Management | 15672 |

## Endpoints

### REST API

| Metodo | Endpoint | Descricao |
|--------|----------|-----------|
| POST | /order | Criar order |
| GET | /order | Listar orders |

### gRPC

| Servico | Metodo | Descricao |
|---------|--------|-----------|
| OrderService | CreateOrder | Criar order |
| OrderService | ListOrders | Listar orders |

### GraphQL

| Tipo | Campo | Descricao |
|------|-------|-----------|
| Mutation | createOrder | Criar order |
| Query | listOrders | Listar orders |

## Exemplos de Uso

### REST API

**Criar Order:**
```bash
curl -X POST http://localhost:8000/order \
  -H "Content-Type: application/json" \
  -d '{"id": "order-001", "price": 100.50, "tax": 10.05}'
```

**Listar Orders:**
```bash
curl http://localhost:8000/order
```

### gRPC

**Criar Order:**
```bash
grpcurl -plaintext -d '{"id": "order-002", "price": 200.0, "tax": 20.0}' \
  localhost:50051 pb.OrderService/CreateOrder
```

**Listar Orders:**
```bash
grpcurl -plaintext localhost:50051 pb.OrderService/ListOrders
```

### GraphQL

Acesse o GraphQL Playground em: http://localhost:8080

**Criar Order:**
```graphql
mutation {
  createOrder(input: {id: "order-003", Price: 300.0, Tax: 30.0}) {
    id
    Price
    Tax
    FinalPrice
  }
}
```

**Listar Orders:**
```graphql
query {
  listOrders {
    id
    Price
    Tax
    FinalPrice
  }
}
```

## Estrutura do Projeto

```
cmd/ordersystem/          # Ponto de entrada
internal/
    entity/               # Dominio
    usecase/              # Casos de uso
    event/                # Sistema de eventos
    infra/
        database/         # Repository MySQL
        web/              # Handlers HTTP
        grpc/             # Servicos gRPC
        graph/            # GraphQL
pkg/events/               # Event dispatcher
api/                      # Arquivos .http para testes
sql/migrations/           # Scripts SQL
```

## Comandos Uteis

```bash
# Compilar
go build ./...

# Executar testes
go test ./...

# Regenerar Wire
cd cmd/ordersystem && wire

# Regenerar gRPC
protoc --go_out=. --go-grpc_out=. internal/infra/grpc/protofiles/order.proto

# Regenerar GraphQL
go run github.com/99designs/gqlgen generate
```

## Credenciais Padrao

**MySQL:**
- User: root
- Password: root
- Database: orders

**RabbitMQ:**
- User: guest
- Password: guest
