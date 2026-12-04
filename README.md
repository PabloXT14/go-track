# 🎯 Go Track

Uma API HTTP escrita em Go para estudar logging, middlewares HTTP, serialização JSON e gerenciamento de usuários em memória.

## ✨ Funcionalidades

- Consulta de usuários por ID.
- Cadastro de novos usuários.
- Respostas padronizadas em JSON.
- Middleware de recuperação de falhas, identificação de requisições e registro de logs.
- Logging estruturado com `slog` e integração com `zap`.
- Ocultação de senhas em logs e respostas JSON.
- Limite de 10 KB no corpo das requisições.

## 📝 Requisitos

- [Go](https://go.dev/dl/) 1.27 ou superior.

## ⚙️ Executando o projeto

Clone o repositório e entre na pasta:

```bash
git clone https://github.com/PabloXT14/go-track.git
cd go-track
```

Baixe as dependências e inicie o servidor:

```bash
go mod download
go run .
```

O servidor ficará disponível em `http://localhost:8080`.

## 💻 Uso da API

### Consultar um usuário

```http
GET /users/{id}
```

Exemplo:

```bash
curl "http://localhost:8080/users/1"
```

Resposta:

```json
{
  "data": {
    "username": "John Doe",
    "id": "1",
    "role": "admin"
  }
}
```

O campo `password` não é incluído na resposta.

### Cadastrar um usuário

```http
POST /users
Content-Type: application/json
```

Exemplo:

```bash
curl -X POST "http://localhost:8080/users" \
  -H "Content-Type: application/json" \
  -d '{"username":"Maria Silva","role":"user","password":"senha-secreta"}'
```

Resposta:

```json
{
  "data": {
    "username": "Maria Silva",
    "id": "5",
    "role": "user"
  }
}
```

## ⚠️ Respostas de erro

Usuário inexistente:

```json
{
  "error": "User not found"
}
```

Outros erros possíveis:

```json
{ "error": "Request body too large" }
```

```json
{ "error": "Invalid JSON in request body" }
```

```json
{ "error": "Something went wrong" }
```

## 🛠 Tecnologias

- [Go](https://go.dev/)
- [Chi](https://github.com/go-chi/chi) para roteamento e middlewares HTTP.
- [slog](https://pkg.go.dev/log/slog) para logging estruturado.
- [Zap](https://github.com/uber-go/zap) para integração com o logging do Go.

<p align="center">
  Feito com 💜 por Pablo Alan 👋🏽 <a href="https://www.linkedin.com/in/pabloalan/" target="_blank">Entre em contato!</a>
</p>
