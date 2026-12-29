# Busato Hub

Ferramenta de apoio ao ERP — monólito modular com backend Go e frontend React.

## Estrutura

```
busato_hub/
├── backend/    # API REST (Go + Gin + sqlx)
├── frontend/   # SPA (React + TypeScript + Ant Design)
└── .cursor/    # Regras do Cursor AI
```

## Pré-requisitos

- Go 1.22+
- Node.js 20+
- SQL Server (atual) ou PostgreSQL (futuro)

## Backend

```bash
cd backend
cp .env.example .env   # configure as credenciais
go run ./cmd/server
```

API disponível em `http://localhost:8080`.

Com o frontend compilado (`npm run build`), a interface também fica em `http://localhost:8080`.

## Frontend

```bash
cd frontend
npm install
npm run dev
```

App disponível em `http://localhost:5173`.

## Banco de Dados

Configure `DB_DRIVER` no `.env`:

| Driver     | Valor        | Uso                    |
|------------|--------------|------------------------|
| SQL Server | `sqlserver`  | Ambiente atual (on-prem) |
| PostgreSQL | `postgres`   | Futuro (Neon)          |
