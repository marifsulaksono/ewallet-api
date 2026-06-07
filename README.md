# E-Wallet API

A scalable and secure E-Wallet API built with Go, focusing on consistent transactional operations for financial data.

## Table of Contents

- [Overview](#overview)
- [Key Features](#key-features)
- [Tech Stack](#tech-stack)
- [API Documentation](#api-documentation)
- [Installation](#installation)
- [Running the Project](#running-the-project)
- [Contact](#contact)

## Overview

This project is an E-Wallet API implemented with clean architecture principles. It provides robust endpoints for managing user wallets, performing top-ups, making payments, and transferring funds between wallets.

The system emphasizes **data consistency** by employing atomic database transactions (`RunInTransaction`) and database-level constraints to ensure financial integrity, preventing issues such as negative balances or race conditions.

## Key Features

- **Transactional Consistency:** Atomic operations across wallet balance updates and ledger entries.
- **Concurrency Control:** Utilizes `SELECT FOR UPDATE` locking to prevent race conditions during concurrent balance modifications.
- **Database Constraints:** Enforces non-negative balances at the database level.
- **Idempotency:** Support for idempotency keys to prevent duplicate transaction processing.
- **Clean Architecture:** Separated concerns between API, Service, Repository, and Model layers.

## Tech Stack

- Go 1.25
- Echo V4 (Web Framework)
- MySQL (GORM)
- Redis (Caching & Idempotency)
- JWT V5 (Authentication)
- `testify` & `gomock` (Testing)
- `viper` (Configuration)
- `logrus` (Logging)

## API Documentation

The API endpoints are documented using the OpenAPI specification. You can find the documentation file at:
`specs/openapi.yaml`

## Folder Structure

```
ewallet-api/
├── cmd/                 # Application entry points
├── internal/            # Business logic and layers
│   ├── api/             # Controllers, routes, middleware
│   ├── repository/      # Data access layer (with transactional support)
│   ├── service/         # Business logic layer
│   ├── model/           # Database models
│   └── pkg/             # Helper utilities (Context, JWT, Crypto)
├── migrations/          # SQL migration files
├── specs/               # API specifications (OpenAPI)
└── Makefile             # Command Shortcuts
```

## Getting Started

### Installation

1. Clone the repository:
   ```sh
   git clone <repository-url>
   ```
2. Setup environment variables:
   ```sh
   cp .env.example .env
   # Adjust .env file as needed
   ```

### Running the Project

#### Locally

- `make run` - Run the API server.
- `make mock` - Regenerate mocks for testing.
- `make test` - Run all unit tests to ensure system integrity.

#### With Docker

1. Ensure you have Docker and Docker Compose installed.
2. Build and run the containers:
   ```sh
   docker-compose up --build
   ```
3. Run migrations (since it's not automated in Docker):
   ```sh
   # Run migrations from your local machine
   go run cmd/migration/main.go up
   ```

## Contact

For more information, please contact:

- [LinkedIn](https://www.linkedin.com/in/marifsulaksono/)
- [Email](mailto:marifsulaksono@gmail.com)
