# Dev Feed Backend

API REST em Go que espelha o [`DevFeedBackend`](../DevFeedBackend) (.NET), mantido sem alterações. Feed público de posts com geolocalização; escrita restrita ao autor, com JWT (HS256), refresh token, bcrypt, SQLite e Swagger.

## Stack

| Item | Tecnologia |
|------|------------|
| Linguagem | Go 1.26 |
| Roteamento | Chi v5 + `go-chi/cors` |
| Banco | SQLite (`modernc.org/sqlite`, sem CGO) |
| Auth | `golang-jwt/jwt/v5` + `golang.org/x/crypto/bcrypt` |
| Swagger | `swaggo/swag` v1.16.4 + `http-swagger/v2` (somente com `APP_ENV=development`) |
| Logs | `log/slog` (`LOG_FORMAT=json` ou `text`) |

## Executar

```bash
go run ./cmd/api                  # http://localhost:8080
APP_ENV=development PORT=8094 go run ./cmd/api
```

Com Docker/Kiri: `docker compose up -d` (porta `8094`).

## Configuração (variáveis de ambiente)

| Variável | Padrão | Descrição |
|----------|--------|-----------|
| `PORT` | `8080` | Porta HTTP |
| `APP_ENV` | vazio | `development` libera Swagger e CORS para qualquer origem |
| `CORS_ALLOWED_ORIGINS` | vazio | Origens permitidas fora de `development` (separadas por vírgula) |
| `LOG_FORMAT` | `text` | `json` para logs estruturados |
| `DATABASE_PATH` | `dev_feed.db` | Arquivo SQLite (criado com migração automática) |
| `JWT_KEY` | valor de desenvolvimento | **Troque em produção** |
| `JWT_ISSUER` / `JWT_AUDIENCE` | `dev-feed` | Emissor e audiência do token |
| `JWT_EXPIRES_MINUTES` | `60` | Validade do access token |
| `JWT_REFRESH_EXPIRES_DAYS` | `7` | Validade do refresh token |

## Endpoints

Erros seguem `{"message": "..."}`. Escrita exige `Authorization: Bearer <token>`.

| Método | Rota | Descrição |
|--------|------|-----------|
| `POST` | `/api/v1/auth/register` | Cadastro; retorna tokens e usuário |
| `POST` | `/api/v1/auth/login` | Login |
| `POST` | `/api/v1/auth/refresh` | Rotaciona o refresh token |
| `POST` | `/api/v1/auth/logout` | Revoga o refresh token |
| `GET` | `/api/v1/auth/me` | Perfil do usuário autenticado |
| `GET` | `/api/v1/posts` | Feed público (mais recentes primeiro) |
| `GET` | `/api/v1/posts/{id}` | Detalhe público do post |
| `POST` | `/api/v1/posts` | Cria post (autenticado) |
| `PUT` | `/api/v1/posts/{id}` | Atualiza post do próprio autor (403 para outros) |
| `DELETE` | `/api/v1/posts/{id}` | Remove post do próprio autor (403 para outros) |

## Testes

```bash
make test          # go test ./... -race -count=1
make swagger       # regenera docs/ (exige swag instalado)
make smoke         # smoke E2E com o servidor rodando (BASE_URL)
```

Os testes E2E sobem o roteador completo com SQLite em memória via `httptest`.

## Diferenças em relação ao .NET

- Migrações EF Core foram traduzidas para SQL (`CREATE TABLE IF NOT EXISTS`); o arquivo SQLite não é compartilhado com o projeto .NET.
- Datas são gravadas como texto ISO UTC de largura fixa; preços como `REAL`.
- Docker usa imagem `distroless` com `/data` gravável para o banco.
