# Pauta

Chat de trabalho por workspace: canais, mensagens diretas, threads, busca e arquivos, com administração de pessoas, grupos e perfis de acesso (RBAC). Inclui o acesso por código para equipes de campo, que entram sem e-mail corporativo.

## Stack

- [Laravel Go](https://laravel.com/go) (Go 1.27+) com Inertia, React, TypeScript e Tailwind
- PostgreSQL
- Armazenamento de objetos compatível com S3: MinIO em desenvolvimento, AWS S3 em produção (só muda o `.env`)
- Reverb (WebSockets) para tempo real

## Rodar localmente

```bash
docker compose up -d      # Postgres, MinIO e Mailpit
cp .env.example .env
laravel migrate
laravel dev               # app, fila e Vite
laravel reverb:start      # WebSockets, em outro terminal
```

A aplicação sobe em http://127.0.0.1:8000.

## Testes

```bash
go test ./...
npm run check
```
