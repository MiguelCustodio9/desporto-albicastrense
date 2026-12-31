# Desporto Albicastrense

Portal desportivo dedicado ao futebol e futsal no distrito de Castelo Branco.

## Stack
- Frontend: SvelteKit + JavaScript
- API: Go + pgx (PostgreSQL)
- Base de dados: PostgreSQL
- Frontend hosting: Cloudflare Pages
- API hosting: Docker-ready (deploy separado)

## Requisitos
- Node.js 20.19+ (ou versão compatível com a versão atual do SvelteKit)
- npm
- Go 1.23+
- Docker Desktop (opcional, para PostgreSQL local)

## Estrutura
```text
apps/
  web/       # SvelteKit
  api/       # Go REST API
database/
  migrations/
infra/
  docker-compose.yml
```

## Desenvolvimento local

### 1. Base de dados
Na raiz:
```bash
docker compose -f infra/docker-compose.yml up -d
```

### 2. API Go
```bash
cd apps/api
cp .env.example .env
# Preenche SMTP_* e BOOTSTRAP_ADMIN_* no ficheiro .env
go mod tidy
go run ./cmd/server
```
API: http://localhost:8080

### 3. Frontend
Noutro terminal:
```bash
cd apps/web
npm install
cp .env.example .env
npm run dev
```
Frontend: http://localhost:5173

## Variáveis
- `DATABASE_URL`: ligação PostgreSQL da API.
- `PORT`: porta HTTP da API (predefinição 8080).
- `PUBLIC_API_BASE_URL`: URL pública da API consumida pelo frontend.
- `ALLOWED_ORIGINS`: origens autorizadas pela política CORS.
- `PUBLIC_APP_URL`: endereço do frontend usado nos links de confirmação.
- `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM`: serviço de email para verificação de contas.
- `COOKIE_SECURE`: usar `true` em produção HTTPS (ativa cookies Secure e SameSite=None); `false` em desenvolvimento local.
- `BOOTSTRAP_ADMIN_EMAIL`, `BOOTSTRAP_ADMIN_PASSWORD`, `BOOTSTRAP_ADMIN_NAME`: criação idempotente do administrador inicial. A palavra-passe deve ter pelo menos 16 caracteres e estas variáveis só devem existir no ambiente privado do servidor.

## Primeira fase
A API disponibiliza consulta pública de concelhos, modalidades e clubes validados. Inclui registo com confirmação de email, autenticação por sessão HttpOnly, envio de sugestões por utilizadores autenticados, histórico individual e moderação administrativa. As palavras-passe são derivadas com Argon2id e apenas hashes dos tokens de sessão/verificação são guardados na base de dados.

## Âmbito do portal
Futebol e futsal, masculino e feminino, todos os escalões e competições distritais/nacionais com clubes do distrito de Castelo Branco. Abrange os 11 concelhos:
Castelo Branco, Covilhã, Fundão, Belmonte, Penamacor, Idanha-a-Nova, Oleiros, Proença-a-Nova, Sertã, Vila de Rei e Vila Velha de Ródão.

## Endpoints públicos\n- `GET /api/v1` — identificação e versão da API.\n- `GET /api/v1/health` — estado da API e ligação à base de dados.\n- `GET /api/v1/municipalities` — lista dos 11 concelhos.\n- `GET /api/v1/modalities` — Futebol e Futsal.\n- `GET /api/v1/clubs` — clubes validados, com `q`, `municipality`, `limit` e `offset`.\n\nExemplo: `/api/v1/clubs?municipality=castelo-branco&q=benfica&limit=20&offset=0`. Os clubes pendentes ou arquivados nunca são devolvidos neste endpoint público.\n\n## Autenticação e sugestões

- `POST /api/v1/auth/register` — cria conta pendente e envia confirmação por email.
- `POST /api/v1/auth/verify-email` — confirma o endereço e ativa a conta.
- `POST /api/v1/auth/login` — inicia sessão através de cookie HttpOnly.
- `POST /api/v1/auth/logout` — revoga a sessão.
- `GET /api/v1/auth/me` — devolve a conta autenticada.
- `POST /api/v1/submissions` — envia uma sugestão (requer sessão).
- `GET /api/v1/submissions/mine` — lista as sugestões do utilizador autenticado.
- `GET /api/v1/admin/submissions?status=pending` — fila de moderação (admin).
- `PATCH /api/v1/admin/submissions/{id}` — aprova ou rejeita uma sugestão (admin).

Páginas: `/registo`, `/entrar`, `/verificar-email`, `/sugestoes` e `/admin/sugestoes`.

A aprovação regista a decisão editorial; a aplicação automática da alteração aos registos oficiais será implementada quando estiver definido o mapeamento de cada tipo de sugestão. Não existe escrita direta dos utilizadores nas tabelas públicas.

## Segurança

Nunca colocar credenciais reais no Git. Configurar SMTP e as credenciais do administrador no ambiente privado do servidor. Em produção, usar HTTPS e `COOKIE_SECURE=true`. Não disponibilizar o registo até o envio de email estar corretamente configurado.
