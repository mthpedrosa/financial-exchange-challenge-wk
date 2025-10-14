# Financial Exchange Worker ⚡

[![Go version](https://img.shields.io/badge/go-1.22+-00ADD8.svg)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

Worker responsável pelo processamento das ordens publicadas pela [API Financial Exchange Challenge](https://github.com/seu-usuario/financial-exchange-challenge).  
Este serviço consome mensagens da fila **RabbitMQ**, realiza o matching das ordens, executa transferências de saldo entre contas e atualiza o status das ordens no banco de dados.

---

## ✨ Features

- **Consumo assíncrono de ordens via RabbitMQ**
- **Matching Engine:** Casa ordens de compra e venda, incluindo execução parcial
- **Transferência de saldo entre contas**
- **Atualização de status das ordens**
- **Arquitetura Hexagonal:** Fácil manutenção e testes
- **Pronto para rodar em Docker**

---

## 🚀 Rodando com Docker (Método Recomendado)

### Pré-requisitos

- [Docker](https://www.docker.com/get-started/)
- [Docker Compose](https://docs.docker.com/compose/install/)

### Passo 1: Clone o Repositório

```sh
git clone <url-deste-repositorio>
cd financial-exchange-challenge-wk
```

### Passo 2: Crie o Arquivo de Ambiente (`.env`)

Crie um arquivo `.env` na raiz do projeto com as variáveis de conexão:

```env
DATABASE_URL=postgresql://user:password@db:5432/financial_exchange?sslmode=disable
RABBITMQ_URL=amqp://guest:guest@rabbitmq:5672/
```

### Passo 3: Suba os Contêineres

```sh
docker-compose up --build -d
```

---

## 🛠️ Rodando Localmente (Desenvolvimento)

1. Suba as dependências com Docker Compose:

   ```sh
   docker-compose up -d db rabbitmq
   ```

2. Crie o `.env` usando `localhost`:

   ```env
   DATABASE_URL=postgresql://user:password@localhost:5432/financial_exchange?sslmode=disable
   RABBITMQ_URL=amqp://guest:guest@localhost:5672/
   ```

3. Instale as dependências:

   ```sh
   go mod tidy
   ```

4. Rode o worker:

   ```sh
   go run ./cmd/main.go
   ```

---

## 🧪 Testes

Para rodar os testes:

```sh
go test ./...
```

---

## 📚 Como Funciona

- O worker consome ordens da fila `orders` no RabbitMQ.
- Ao receber uma ordem, executa o matching com ordens opostas no banco.
- Realiza transferências de saldo entre contas conforme as ordens são casadas.
- Atualiza o status das ordens (parcial, completa, etc).
- Garante atomicidade das operações com transações no banco.

---

## 🏛️ Arquitetura

- **`internal/`**: Núcleo da aplicação (domínio, casos de uso, adaptadores).
- **`cmd/`**: Ponto de entrada do worker.

Este projeto segue a **Arquitetura Hexagonal (Ports and Adapters)**, promovendo desacoplamento e testabilidade.

---

## 🔗 Parceria

Este worker deve ser utilizado em conjunto com a [API Financial Exchange Challenge](https://github.com/seu-usuario/financial-exchange-challenge), responsável por expor os endpoints REST e publicar as ordens na fila.

---

## 👨‍💻 Desenvolvido por

[<img src="https://upload.wikimedia.org/wikipedia/commons/thumb/8/81/LinkedIn_icon.svg/1024px-LinkedIn_icon.svg.png" width="100px;" alt="Matheus Pedrosa"/><br><sub><b>Matheus Pedrosa</b></sub>](https://www.linkedin.com/in/matheus-pedrosa-custodio/)