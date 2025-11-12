# VR Project - Sistema de Notificações

API REST em Go para gerenciamento de notificações assíncronas com RabbitMQ.

## Tecnologias

- Go 1.23
- RabbitMQ (CloudAMQP)
- Chi Router
- Wire (Dependency Injection)
- Docker

## Pré-requisitos

**Opção 1 - Local:**
- Go 1.23+
- Git

**Opção 2 - Docker:**
- Docker
- Docker Compose

## Instalação

Clone o repositório:

```bash
git clone <url-do-repositorio>
cd vr_project_back
```

### Executar Localmente

Instalar dependências:

```bash
go mod download
```

Gerar código Wire:

```bash
go install github.com/google/wire/cmd/wire@latest
cd config/di && wire && cd ../..
```

Executar aplicação:

```bash
go run cmd/main.go
```

### Executar com Docker

```bash
docker compose up -d --build
```

Ver logs:

```bash
docker compose logs -f app
```

Parar aplicação:

```bash
docker compose down
```

## Testando a API

### Health Check

```bash
curl http://localhost:8080/health
```

### Enviar Notificação

```bash
curl -X POST http://localhost:8080/api/notificar \
  -H "Content-Type: application/json" \
  -d '{"conteudoMensagem": "Teste de notificação"}'
```

Resposta:

```json
{
  "success": true,
  "message": "Notification queued successfully",
  "data": {
    "mensagemId": "uuid-gerado",
    "status": "ENFILEIRADO"
  }
}
```

### Consultar Status

```bash
curl http://localhost:8080/api/notificacao/status/{mensagemId}
```

Resposta:

```json
{
  "success": true,
  "message": "Status retrieved successfully",
  "data": {
    "mensagemId": "uuid",
    "status": "PROCESSADO_SUCESSO"
  }
}
```

Possíveis status: `AGUARDANDO_PROCESSAMENTO`, `PROCESSADO_SUCESSO`, `FALHA_PROCESSAMENTO`

## Executar Testes

```bash
go test -v ./tests/...
```

Com coverage:

```bash
go test -v -coverprofile=coverage.out ./tests/...
go tool cover -html=coverage.out
```

## Endpoints

### GET /health
Verifica saúde da aplicação.

**Resposta:** `OK`

### POST /api/notificar
Envia uma nova notificação.

**Request:**
```json
{
  "conteudoMensagem": "string (obrigatório)"
}
```

**Response 202:**
```json
{
  "success": true,
  "message": "Notification queued successfully",
  "data": {
    "mensagemId": "uuid",
    "status": "ENFILEIRADO"
  }
}
```

### GET /api/notificacao/status/{messageId}
Consulta status de uma notificação.

**Response 200:**
```json
{
  "success": true,
  "message": "Status retrieved successfully",
  "data": {
    "mensagemId": "uuid",
    "status": "PROCESSADO_SUCESSO"
  }
}
```

## Arquitetura

O projeto segue Clean Architecture com 3 camadas:

```
internal/
├── domain/        # Entidades, interfaces de repositórios e use cases
├── data/          # Implementações de repositórios
└── infra/         # RabbitMQ, HTTP handlers, routes
```

**Fluxo:**
1. Cliente envia POST para `/api/notificar`
2. Handler valida e chama use case
3. Use case salva notificação em memória
4. Publisher envia mensagem para fila RabbitMQ
5. Consumer processa mensagem (1-2s)
6. Status é atualizado e publicado na fila de status
7. Cliente consulta status via GET

## Filas RabbitMQ

- `fila.notificacao.entrada.joao_remonato` - Recebe notificações
- `fila.notificacao.status.joao_remonato` - Recebe atualizações de status

## Configuração

Variáveis de ambiente em `config/.env`:

```env
SERVER_PORT=8080
RABBITMQ_HOST=jaragua-01.lmq.cloudamqp.com
RABBITMQ_USER=bjnuffmq
RABBITMQ_PASSWORD=gj-YQIiEXyfxQxjsZtiYDKeXIT8ppUq7
RABBITMQ_VHOST=bjnuffmq
NAME_IDENTIFIER=joao_remonato
JWT_SECRET=Kx9Qp2Wy8Zm5Nv7Rf3Ht6Jl4Bg1Cd0Xe9Aq8Ws7Yv5Tm3Rn6Pj4Lk2Mh1Gh0
JWT_EXPIRES_IN_MIN=1440
```

## Troubleshooting

**Porta em uso:**
```
listen tcp :8080: bind: address already in use
```
Solução: Alterar `SERVER_PORT` no `.env`

**Erro RabbitMQ:**
```
Exception (403) Reason: "username or password not allowed"
```
Solução: Verificar credenciais no `.env`

**Wire não gera código:**
```bash
cd config/di && rm -f wire_gen.go && wire && cd ../..
```

## Notas

- Processamento simula 90% sucesso e 10% falha
- Tempo de processamento: 1-2 segundos (aleatório)
- Dados armazenados em memória (não persistem após restart)
- Consumer roda em goroutine separada