# Internal Funds Transfer Service

HTTP service for creating accounts, querying balances, and executing internal transfers backed by PostgreSQL.

## Features

- `POST /accounts` to create an account with an initial balance.
- `GET /accounts/{account_id}` to fetch the latest balance.
- `POST /transactions` to move funds between accounts atomically with balance checks.
- Automatic schema migration on startup and input validation with clear error responses.

## Prerequisites

- Go 1.25+
- PostgreSQL 15 running locally (create a database the service can access)

## Quick Start

1. Ensure PostgreSQL 15 is running and create a database/user (example assumes user/pass `funds` and DB `funds`).  
   - Homebrew example:
     ```bash
     brew services start postgresql@15
     createuser funds --interactive --pwprompt    # set password to "funds"
     createdb funds --owner=funds
     ```
2. Configure connectivity:`
   ```bash
   export DATABASE_URL="postgres://funds:funds@localhost:5432/funds?sslmode=disable"
   ```
3. Start the API:
   ```bash
   go run ./cmd/server
   ```

### Optional: Run Postgres via Docker

If you prefer containerized infrastructure, a compose file is provided:

```bash
docker compose up -d db
export DATABASE_URL="postgres://funds:funds@localhost:5432/funds?sslmode=disable"
go run ./cmd/server
```

The server listens on `:8080` by default. Override with `SERVER_ADDR`.

## API

### Create Account

```
POST /accounts
{
  "account_id": 1,
  "initial_balance": "100.00"
}
```

Returns `201 Created` with an empty body on success.

### Get Account

```
GET /accounts/1
```

Response:

```json
{
  "account_id": 1,
  "balance": "100.00"
}
```

### Submit Transaction

```
POST /transactions
{
  "source_account_id": 1,
  "destination_account_id": 2,
  "amount": "50.25"
}
```

Response:

```json
{
  "transaction_id": 42,
  "amount": "50.25"
}
```

Errors return a JSON body `{"error":"message"}` with an appropriate HTTP status:

- `400` invalid payload or same account transfer
- `404` account missing
- `409` duplicate account creation
- `422` insufficient funds
- `500` unexpected server issues

## Testing

```bash
go test ./...
```

## Assumptions

- Currency is uniform across accounts; no FX conversions.
- Monetary values use arbitrary precision decimals stored in PostgreSQL `NUMERIC(20,5)`.
- Authentication/authorization is out of scope for this service.
