# Pauta

Chat de trabalho por workspace: canais, mensagens diretas, threads, busca e arquivos, com administração de pessoas, grupos e perfis de acesso (RBAC). Inclui o acesso por código para equipes de campo, que entram sem e-mail corporativo.

## Stack

- [Laravel Go](https://laravel.com/go) (Go 1.27+) com Inertia, React, TypeScript e Tailwind
- PostgreSQL
- Armazenamento de objetos compatível com S3: MinIO em desenvolvimento, AWS S3 em produção (só muda o `.env`)
- Reverb (WebSockets) para tempo real

## Rodar localmente

```bash
docker compose up -d      # Postgres, MinIO (bucket privado "pauta") e Mailpit
cp .env.example .env
laravel key:generate
npm install
laravel migrate
laravel dev               # app, fila e Vite
laravel reverb:start      # WebSockets, em outro terminal
```

Painéis locais: MinIO em http://127.0.0.1:9001 (usuário `pauta`, senha `pauta-secret`) e Mailpit em http://127.0.0.1:8025.

No Podman com SELinux, toda pasta do disco montada num contêiner leva `:Z`.

A aplicação sobe em http://127.0.0.1:8000.

## Testes

```bash
go test ./...
npm run check
```
