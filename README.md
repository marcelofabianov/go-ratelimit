# Rate Limiter

Este é um projeto de exemplo que implementa um Rate Limiter (limitador de taxa) em Go.

## Features

*   Rate Limiting baseado em IP ou API Key.
*   Armazenamento em Redis para persistência e compartilhamento de estado entre múltiplas instâncias.
*   Configuração flexível através de variáveis de ambiente.

## Pré-requisitos

*   [Docker](https://docs.docker.com/get-docker/)
*   [Docker Compose](https://docs.docker.com/compose/install/)

## Como Rodar

1.  **Clone o repositório:**

    ```bash
    git clone <URL_DO_REPOSITORIO>
    cd ratelimit
    ```

2.  **Crie um arquivo `.env` a partir do exemplo:**

    ```bash
    cp .env.example .env
    ```

    Você pode customizar as variáveis de ambiente no arquivo `.env` se necessário.

3.  **Suba os containers com Docker Compose:**

    ```bash
    docker-compose up -d --build
    ```

    Isso irá construir a imagem da aplicação Go, e iniciar os containers da aplicação e do Redis.

## Como Testar

Para testar o rate limiter, você pode usar o `curl`. O rate limiter está configurado para permitir um certo número de requisições por segundo (configurável no `.env`).

**Requisição bem-sucedida:**

```bash
curl -v http://localhost:8080
```

**Testando o limite:**

Você pode usar um loop para enviar múltiplas requisições e ver o rate limiter em ação.

```bash
for i in {1..10}; do curl -o /dev/null -s -w "Request %{http_code}\n" http://localhost:8080; done
```

Quando o limite for excedido, você receberá uma resposta com status `429 Too Many Requests`.

## Estrutura do Projeto

```
.
├── cmd
│   └── server
│       └── main.go         # Ponto de entrada da aplicação
├── internal
│   ├── config
│   │   └── config.go       # Carregamento de configurações
│   ├── limiter
│   │   ├── limiter.go      # Lógica do Rate Limiter
│   │   └── storage
│   │       ├── redis.go    # Implementação do storage em Redis
│   │       └── storage.go  # Interface do storage
│   └── middleware
│       └── middleware.go   # Middleware de Rate Limiting para HTTP
├── .env.example            # Exemplo de arquivo de configuração
├── .gitignore
├── docker-compose.yml      # Orquestração dos containers
├── Dockerfile              # Build da imagem da aplicação
├── go.mod
├── go.sum
└── README.md
```
