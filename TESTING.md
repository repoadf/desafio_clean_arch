# Guia de Testes - Order System

Este documento descreve como testar a aplicação Order System de diferentes formas.

## Índice

1. [Testes Automatizados](#testes-automatizados)
2. [Testes Manuais - REST API](#testes-manuais---rest-api)
3. [Testes Manuais - gRPC](#testes-manuais---grpc)
4. [Testes Manuais - GraphQL](#testes-manuais---graphql)
5. [Configuração do Ambiente](#configuração-do-ambiente)

---

## Testes Automatizados

### Executar Todos os Testes

```bash
go test ./...
```

### Executar Testes com Verbosidade

```bash
go test -v ./...
```

### Executar Testes de um Pacote Específico

```bash
# Testes da entidade Order
go test ./internal/entity/...

# Testes dos casos de uso
go test ./internal/usecase/...

# Testes do repositório (integração com SQLite)
go test ./internal/infra/database/...

# Testes do event dispatcher
go test ./pkg/events/...
```

### Executar Testes com Cobertura

```bash
go test -cover ./...
```

### Executar Testes com Cobertura Detalhada

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Testes Disponíveis

#### 1. Testes de Entidade (`internal/entity/order_test.go`)
- Validação de ID vazio
- Validação de preço vazio
- Validação de taxa vazia
- Criação de order válida
- Cálculo de preço final

#### 2. Testes de Caso de Uso (`internal/usecase/list_orders_test.go`)
- Listagem de orders vazia
- Listagem de orders com dados

#### 3. Testes de Repositório (`internal/infra/database/order_repository_test.go`)
- Persistência de order no banco de dados (SQLite em memória)

#### 4. Testes de Event Dispatcher (`pkg/events/event_dispatcher_test.go`)
- Disparo de eventos

---

## Testes Manuais - REST API

### Pré-requisitos

1. Subir a infraestrutura:
```bash
docker compose up -d
```

2. Criar arquivo `.env` (veja seção [Configuração do Ambiente](#configuração-do-ambiente))

3. Executar a aplicação:
```bash
go run cmd/ordersystem/main.go cmd/ordersystem/wire_gen.go
```

### Criar Order

```bash
curl -X POST http://localhost:8000/order \
  -H "Content-Type: application/json" \
  -d '{"id": "order-001", "price": 100.50, "tax": 10.05}'
```

**Resposta esperada:**
```json
{
  "id": "order-001",
  "price": 100.5,
  "tax": 10.05,
  "final_price": 110.55
}
```

### Listar Orders

```bash
curl http://localhost:8000/order
```

**Resposta esperada:**
```json
[
  {
    "id": "order-001",
    "price": 100.5,
    "tax": 10.05,
    "final_price": 110.55
  }
]
```

### Usando arquivo HTTP (VS Code REST Client)

O arquivo `api/api.http` contém requisições prontas para uso:

1. Abra o arquivo `api/api.http` no VS Code
2. Instale a extensão "REST Client" se necessário
3. Clique em "Send Request" acima de cada requisição

---

## Testes Manuais - gRPC

### Pré-requisitos

Instalar `grpcurl`:
```bash
# Windows (via Chocolatey)
choco install grpcurl

# macOS
brew install grpcurl

# Linux
# Baixar de: https://github.com/fullstorydev/grpcurl/releases
```

### Criar Order

```bash
grpcurl -plaintext -d '{"id": "order-002", "price": 200.0, "tax": 20.0}' \
  localhost:50051 pb.OrderService/CreateOrder
```

**Resposta esperada:**
```json
{
  "id": "order-002",
  "price": 200.0,
  "tax": 20.0,
  "finalPrice": 220.0
}
```

### Listar Orders

```bash
grpcurl -plaintext localhost:50051 pb.OrderService/ListOrders
```

**Resposta esperada:**
```json
{
  "orders": [
    {
      "id": "order-001",
      "price": 100.5,
      "tax": 10.05,
      "finalPrice": 110.55
    },
    {
      "id": "order-002",
      "price": 200.0,
      "tax": 20.0,
      "finalPrice": 220.0
    }
  ]
}
```

### Listar Serviços Disponíveis

```bash
grpcurl -plaintext localhost:50051 list
```

### Ver Definição de um Serviço

```bash
grpcurl -plaintext localhost:50051 describe pb.OrderService
```

---

## Testes Manuais - GraphQL

### Acessar GraphQL Playground

Abra no navegador: http://localhost:8080

### Criar Order

```graphql
mutation {
  createOrder(input: {
    id: "order-003"
    Price: 300.0
    Tax: 30.0
  }) {
    id
    Price
    Tax
    FinalPrice
  }
}
```

**Resposta esperada:**
```json
{
  "data": {
    "createOrder": {
      "id": "order-003",
      "Price": 300.0,
      "Tax": 30.0,
      "FinalPrice": 330.0
    }
  }
}
```

### Listar Orders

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

**Resposta esperada:**
```json
{
  "data": {
    "listOrders": [
      {
        "id": "order-001",
        "Price": 100.5,
        "Tax": 10.05,
        "FinalPrice": 110.55
      },
      {
        "id": "order-002",
        "Price": 200.0,
        "Tax": 20.0,
        "FinalPrice": 220.0
      },
      {
        "id": "order-003",
        "Price": 300.0,
        "Tax": 30.0,
        "FinalPrice": 330.0
      }
    ]
  }
}
```

---

## Configuração do Ambiente

### 1. Criar arquivo `.env`

Crie um arquivo `.env` na raiz do projeto com o seguinte conteúdo:

```env
DB_DRIVER=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=root
DB_NAME=orders

WEB_SERVER_PORT=8000
GRPC_SERVER_PORT=50051
GRAPHQL_SERVER_PORT=8080
```

### 2. Subir Infraestrutura

```bash
docker compose up -d
```

Isso inicia:
- **MySQL 5.7** na porta 3306
  - User: `root`
  - Password: `root`
  - Database: `orders`
- **RabbitMQ 3** na porta 5672
  - Management UI: http://localhost:15672
  - User: `guest`
  - Password: `guest`

### 3. Verificar Status dos Containers

```bash
docker compose ps
```

### 4. Ver Logs dos Containers

```bash
# Todos os serviços
docker compose logs

# Apenas MySQL
docker compose logs mysql

# Apenas RabbitMQ
docker compose logs rabbitmq
```

### 5. Parar Infraestrutura

```bash
docker compose down
```

### 6. Parar e Remover Volumes

```bash
docker compose down -v
```

---

## Verificação de Saúde da Aplicação

### Verificar se REST API está respondendo

```bash
curl http://localhost:8000/order
```

### Verificar se gRPC está respondendo

```bash
grpcurl -plaintext localhost:50051 list
```

### Verificar se GraphQL está respondendo

Abra no navegador: http://localhost:8080

### Verificar RabbitMQ Management

Abra no navegador: http://localhost:15672
- User: `guest`
- Password: `guest`

---

## Troubleshooting

### Erro: "connection refused" ao conectar no MySQL

- Verifique se o container MySQL está rodando: `docker compose ps`
- Verifique se a porta 3306 está livre
- Verifique as credenciais no arquivo `.env`

### Erro: "connection refused" ao conectar no RabbitMQ

- Verifique se o container RabbitMQ está rodando: `docker compose ps`
- Verifique se a porta 5672 está livre

### Erro: "table doesn't exist"

- Verifique se a migration foi executada
- O arquivo `sql/migrations/001_create_orders_table.sql` é executado automaticamente quando o container MySQL é criado pela primeira vez
- Se necessário, execute manualmente a migration

### Testes falhando

- Execute `go mod tidy` para garantir que todas as dependências estão instaladas
- Execute `go test -v ./...` para ver mensagens de erro detalhadas
- Verifique se não há processos usando as portas configuradas

---

## Comandos Úteis

```bash
# Executar todos os testes
go test ./...

# Executar testes com verbosidade
go test -v ./...

# Executar testes com cobertura
go test -cover ./...

# Compilar o projeto
go build ./...

# Limpar cache de testes
go clean -testcache

# Verificar dependências
go mod verify

# Atualizar dependências
go get -u ./...
go mod tidy
```
