# golang-example-api

API REST de exemplo em Go — um CRUD de tarefas usando apenas a biblioteca padrão
(`net/http` com o roteamento por método/parâmetro do Go 1.22+ e `log/slog`).

## Estrutura

```
cmd/api/main.go             # ponto de entrada, servidor e graceful shutdown
internal/task/task.go       # modelo e armazenamento em memória (thread-safe)
internal/httpapi/handler.go # rotas, handlers JSON e middlewares (log, recover)
internal/httpapi/*_test.go  # testes de integração com httptest
```

## Executar

```bash
go run ./cmd/api          # porta 8080 (ou defina PORT=3000)
go test ./...
```

## Endpoints

| Método | Rota          | Descrição                | Corpo                                |
|--------|---------------|--------------------------|--------------------------------------|
| GET    | `/health`     | Verificação de saúde     | —                                    |
| GET    | `/tasks`      | Lista tarefas            | —                                    |
| POST   | `/tasks`      | Cria tarefa (201)        | `{"title": "..."}`                   |
| GET    | `/tasks/{id}` | Busca tarefa             | —                                    |
| PATCH  | `/tasks/{id}` | Atualiza parcialmente    | `{"title": "...", "done": true}`     |
| DELETE | `/tasks/{id}` | Remove tarefa (204)      | —                                    |

Erros retornam `{"error": "mensagem"}` com status 400, 404, 422 ou 500.

## Exemplos

```bash
curl -X POST localhost:8080/tasks -d '{"title":"Estudar Go"}'
curl localhost:8080/tasks
curl -X PATCH localhost:8080/tasks/1 -d '{"done":true}'
curl -X DELETE localhost:8080/tasks/1
```
