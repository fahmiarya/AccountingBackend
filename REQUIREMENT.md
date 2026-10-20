# Core Accounting App Backend

## 1. Tech Stack
- Go (Golang)
- Gin
- GORM
- Godotenv
- REST API with JSON
- PostgreSQL
- Database migrations: `golang-migrate/migrate`
- Request validation: `go-playground/validator`

## 2. Database Table Definitions

### accounts
- `id`: BIGSERIAL, primary key
- `user_id`: BIGINT, nullable, foreign key if users table exists
- `account_type`: ENUM or VARCHAR (`ASSET`, `LIABILITY`, `EQUITY`, `REVENUE`, `EXPENSE`)
- `account_number`: VARCHAR, unique
- `account_name`: VARCHAR, not null
- `balance`: NUMERIC(20,2), not null, default 0
- `is_active`: BOOLEAN, not null, default true
- `created_at`: TIMESTAMPTZ
- `updated_at`: TIMESTAMPTZ

### transactions
- `id`: UUID, primary key
- `reference_number`: VARCHAR, unique
- `description`: TEXT
- `transaction_date`: DATE, not null
- `status`: VARCHAR (`DRAFT`, `POSTED`, `REVERSED`)
- `created_by`: BIGINT, nullable, foreign key if users table exists
- `created_at`: TIMESTAMPTZ
- `posted_at`: TIMESTAMPTZ, nullable

### journals
- `id`: BIGSERIAL, primary key
- `account_id`: BIGINT, not null, foreign key to `accounts.id`
- `transaction_id`: UUID, not null, foreign key to `transactions.id`
- `entry_type`: CHAR(1), only `D` or `C`
- `amount`: NUMERIC(20,2), not null, greater than zero
- `created_at`: TIMESTAMPTZ

### idempotency_keys
- `id`: UUID, primary key
- `idempotency_key`: VARCHAR, not null, unique
- `transaction_id`: UUID, foreign key to `transactions.id`
- `request_hash`: VARCHAR, nullable
- `created_at`: TIMESTAMPTZ

## 3. Architecture
- Use a layered architecture.
- Separate HTTP handling, business logic, and database access.
- Use Gin for routing, middleware, and HTTP request handling.
- Use GORM for database operations and model mapping.
- Use service-layer functions for accounting rules and transaction orchestration.
- Use repositories when they provide meaningful separation of database access.
- Keep the implementation simple and avoid unnecessary abstractions.

## 4. Project Structure
- `cmd/api`: application entry point
- `internal/config`: environment configuration
- `internal/database`: database connection
- `internal/routes`: route registration
- `internal/controllers`: HTTP handlers
- `internal/services`: business logic
- `internal/repositories`: database access
- `internal/models`: GORM models
- `internal/dto`: request and response structures
- `internal/middleware`: middleware
- `internal/validators`: request validation
- `migrations`: versioned SQL migration files
- `tests`: automated tests

## 5. Accounting Business Rules
- Implement double-entry bookkeeping.
- Every posted transaction must contain at least two journal entries.
- Total debit must equal total credit for each posted transaction.
- Journal amounts must be greater than zero.
- Draft transactions must not affect account balances.
- Posted transactions must not be directly edited or deleted.
- Corrections to posted transactions must use reversing entries.
- Account balances must remain consistent with posted journals.
- Journal entries and balance updates must be committed atomically.
- Use PostgreSQL transactions through GORM.
- Use row-level locking or equivalent concurrency control when updating shared account balances.
- Use a consistent account-locking order to reduce deadlocks.
- Store monetary amounts using NUMERIC, never floating-point types.
- Apply foreign keys, unique constraints, check constraints, and appropriate indexes.

## 6. Idempotency
- Require an idempotency key for transaction-creation requests where duplicate processing is possible.
- Enforce key uniqueness at the database level.
- Register the idempotency key and create the transaction atomically.
- Repeated requests with the same key and equivalent payload must not create duplicate transactions.
- Reusing a key with a different payload must return HTTP 409 Conflict.
- Return the original transaction result when an equivalent request is retried.
- Handle concurrent requests using the same key safely.

## 7. Database and Configuration
- Use PostgreSQL as the primary database.
- Use versioned SQL migrations instead of relying exclusively on GORM AutoMigrate.
- Load local development configuration from `.env` using Godotenv.
- Provide `.env.example` with placeholder values only.
- Never commit credentials or secrets.
- Configure database connection pooling and timeouts appropriately.
- Support graceful shutdown and close database connections cleanly.

## 8. REST API Conventions
- Prefix API endpoints with `/api/v1`.
- Use JSON request and response bodies.
- Use appropriate HTTP methods and status codes.
- Return consistent success and error response structures.
- Validate request payloads before executing business operations.
- Do not expose stack traces, SQL statements, or sensitive internal errors.
- Implement pagination and filtering for list endpoints where appropriate.
- Configure CORS only for explicitly allowed origins if browser access requires it.
- Provide a health-check endpoint.

## 9. Security
- Validate all external input.
- Use parameterized queries and avoid unsafe raw SQL construction.
- Implement authentication and authorization if the application has protected user-specific operations.
- Never trust `user_id` or account ownership supplied by the client without authorization checks.
- Avoid logging credentials, tokens, or sensitive financial information.
- Use secure configuration management for deployment environments.

## 10. Testing
- Write unit tests for accounting business rules.
- Write integration tests against an isolated PostgreSQL test database.
- Test balanced and unbalanced transactions.
- Test rollback when any transaction step fails.
- Test duplicate idempotency keys and concurrent requests.
- Test concurrent updates to the same account.
- Test foreign-key and database constraint violations.
- Test API validation, error responses, and status codes.
- Ensure tests never run destructive operations against production data.

## 11. Development Deliverables
- Working Go module and dependency configuration.
- Database connection and migration setup.
- Initial database migrations.
- Implemented models, services, and API routes.
- `.env.example`.
- README with setup and migration instructions.
- API documentation.
- Automated tests for core accounting operations.
- Application must build and tests must pass before completion.

## 12. Implementation Constraints
- Do not introduce microservices, message brokers, caching layers, or unnecessary dependencies.
- Do not use floating-point types for financial amounts.
- Do not rely exclusively on application-level validation for critical integrity rules.
- Do not permit direct modification or deletion of posted journal entries.
- Do not consider the backend complete merely because CRUD endpoints compile.
- Prioritize correctness, consistency, maintainability, and testability.