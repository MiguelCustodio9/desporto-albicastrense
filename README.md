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

## Primeira fase
A API disponibiliza endpoints públicos para consultar concelhos e modalidades, bem como clubes validados com pesquisa, filtro por concelho e paginação. Inclui ainda endpoint de saúde e ligação PostgreSQL. A base de dados continua sem registos reais de clubes e ainda não existe autenticação.

## Âmbito do portal
Futebol e futsal, masculino e feminino, todos os escalões e competições distritais/nacionais com clubes do distrito de Castelo Branco. Abrange os 11 concelhos:
Castelo Branco, Covilhã, Fundão, Belmonte, Penamacor, Idanha-a-Nova, Oleiros, Proença-a-Nova, Sertã, Vila de Rei e Vila Velha de Ródão.

## Endpoints públicos\n- `GET /api/v1` — identificação e versão da API.\n- `GET /api/v1/health` — estado da API e ligação à base de dados.\n- `GET /api/v1/municipalities` — lista dos 11 concelhos.\n- `GET /api/v1/modalities` — Futebol e Futsal.\n- `GET /api/v1/clubs` — clubes validados, com `q`, `municipality`, `limit` e `offset`.\n\nExemplo: `/api/v1/clubs?municipality=castelo-branco&q=benfica&limit=20&offset=0`. Os clubes pendentes ou arquivados nunca são devolvidos neste endpoint público.\n\n## Segurança
Não colocar credenciais reais no Git. A autenticação, autorização por clube e políticas de acesso serão implementadas numa fase própria antes de disponibilizar operações de escrita publicamente.
