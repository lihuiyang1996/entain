Balance API
================================

This application processes transactions from third-party providers and updates user balances. Built using Golang and PostgreSQL, fully containerized via Docker Compose.

How to Run
----------

1. Unzip the archive: `unzip entain-task-huiyang.zip`
2. Navigate to the project directory: `cd entain`
3. Run the following command: `docker compose up -d`

This will:

- Start PostgreSQL database
- Build and run the Go application
- Run database migrations
- Seed predefined users with IDs: 1, 2, and 3
- Generate Swagger documentation
- Expose API on port 8080

Minimum 1 GB RAM is recommended.

API Endpoints
-------------

1. Get User Balance

Request:
    GET /user/{userId}/balance

Example:
    curl http://localhost:8080/user/1/balance

Response:
- HTTP 200

    {
      "userId": 1,
      "balance": "100.00"
    }

- HTTP 404

    {
      "code": 404,
      "message": "user not found"
    }

- HTTP 500

    {
      "code": 500,
      "message": "internal error"
    }

2. Make Transaction

Request:
    POST /user/{userId}/transaction

Headers:
    Content-Type: application/json
    Source-Type: game  / server / payment

Body:
    {
      "state": "win",
      "amount": "5.00",
      "transactionId": "tx-001"
    }

Response:
- HTTP 200

    {
      "status": "success"
    }

- HTTP 400

    {
      "code": 400,
      "message": "invalid input or transaction already exists"
    }

- HTTP 500

    {
      "code": 500,
      "message": "internal error"
    }

Swagger Documentation
----------------------

Accessible at:
    http://localhost:8080/swagger/index.html

Generated automatically during container startup.

Predefined Users
----------------

The database is seeded with the following users on startup:

- User ID: 1
- User ID: 2
- User ID: 3

You can immediately test transactions and balance queries with these users.

Concurrency & Data Integrity
----------------------------

- Transactions are processed inside database transactions
- Uses pessimistic locking (SELECT ... FOR UPDATE) to ensure balance consistency
- Duplicate transactionIds are ignored (idempotency)
- Negative balances are not allowed


Technologies Used
-----------------

- Go 1.22
- PostgreSQL 13
- GORM
- Docker / Docker Compose
- shopspring/decimal
- swaggo/swag for Swagger documentation
