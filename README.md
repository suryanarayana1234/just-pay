# Just Pay – UPI Payment Application

**Just Pay** is a simulated UPI payment application developed to demonstrate digital wallet management, user authentication, account management and payment transaction processing.

The project follows **Hexagonal Architecture (Ports and Adapters)** to maintain separation between business logic, infrastructure and external interfaces.

> This is an educational and portfolio project. It does not connect to real UPI infrastructure, banks or NPCI payment networks.

## Features

### Authentication and User Management

- User registration with email OTP verification.
- Secure password hashing using bcrypt.
- JWT-based authentication.
- Login using email address or phone number.
- Password reset using OTP.
- User profile management.

### Wallet and Account Management

- Automatic wallet creation after successful OTP verification.
- Unique account IDs and UPI IDs.
- Wallet balance tracking using integer paise.
- INR currency support.
- Account and UPI ID lookup.

### Payment Management

- Send money using UPI IDs.
- Recipient UPI ID verification.
- Wallet top-ups.
- Transaction history.
- Transaction pagination.
- Date-based transaction filtering.
- Transaction reversal.
- Duplicate reversal protection.
- Idempotency support.

### QR Code Payments

- QR code generation for receiving payments.
- QR code download.
- QR code scanning using the device camera.
- Integration with the Send Money workflow.

## Technology Stack

| Component               | Technology             |
| ----------------------- | ---------------------- |
| Backend                 | Go                     |
| HTTP Framework          | Echo                   |
| Architecture            | Hexagonal Architecture |
| Database                | PostgreSQL             |
| Database Driver         | pgx                    |
| Authentication          | JWT                    |
| Password Security       | bcrypt                 |
| Frontend                | React                  |
| Build Tool              | Vite                   |
| Styling                 | Tailwind CSS           |
| Icons                   | Lucide React           |
| QR Generation           | qrcode.react           |
| QR Scanning             | html5-qrcode           |
| Containerization        | Docker                 |
| Container Orchestration | Docker Compose         |

## Project Architecture

The application follows Hexagonal Architecture.

```text
upi-payment-system/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── adapters/
│   │   ├── inbound/
│   │   │   └── http/
│   │   │
│   │   └── outbound/
│   │       ├── email/
│   │       ├── postgres/
│   │       └── security/
│   │
│   ├── application/
│   │
│   ├── domain/
│   │
│   ├── infrastructure/
│   │   ├── config/
│   │   └── database/
│   │
│   └── ports/
│       ├── inbound/
│       └── outbound/
│
├── migrations/
│
├── frontend/
│
├── docs/
│
├── .env.example
├── .gitignore
├── .dockerignore
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── go.sum
```

### Architecture Explanation

**Domain Layer**

- Contains core business entities and domain rules.
- Independent of databases and HTTP frameworks.

**Application Layer**

- Contains application services and business workflows.
- Coordinates user, account and payment operations.

**Inbound Adapters**

- Handle incoming HTTP requests through Echo.
- Convert external requests into application calls.

**Outbound Adapters**

- Implement database repositories, email delivery and security services.

**Ports**

- Define interfaces between the application and external systems.

**Infrastructure**

- Handles database connections and application configuration.

## Database

Just Pay uses PostgreSQL.

Main database tables include:

- users
- accounts
- transactions
- ledger_entries
- registration_otps
- password_reset_otps

Database migration files are available in the `migrations/` directory.

Wallet balances are stored as integer paise to avoid floating-point precision problems.

For example:

- ₹1 = 100 paise
- ₹100 = 10,000 paise
- ₹1,000 = 100,000 paise

## API Endpoints

Base URL:

```text
http://localhost:8080/api/v1
```

### Authentication – Public

| Method | Endpoint                      | Purpose                    |
| ------ | ----------------------------- | -------------------------- |
| POST   | /auth/register                | Start registration         |
| POST   | /auth/verify-registration-otp | Verify registration OTP    |
| POST   | /auth/login                   | User login                 |
| POST   | /auth/forgot-password         | Request password reset OTP |
| POST   | /auth/verify-reset-otp        | Verify password reset OTP  |
| POST   | /auth/reset-password          | Reset password             |

### User and Account – Protected

These endpoints require a valid JWT Bearer token.

| Method | Endpoint                 | Purpose                         |
| ------ | ------------------------ | ------------------------------- |
| GET    | /users/me                | Retrieve user profile           |
| POST   | /accounts                | Create account                  |
| GET    | /accounts/me             | Retrieve current user's account |
| GET    | /accounts/balance        | Retrieve wallet balance         |
| GET    | /accounts/resolve/:upiID | Resolve a UPI ID                |

### Payment – Protected

| Method | Endpoint              | Purpose                      |
| ------ | --------------------- | ---------------------------- |
| POST   | /payments/send        | Send money                   |
| POST   | /payments/top-up      | Add money to wallet          |
| GET    | /payments/history     | Retrieve transaction history |
| GET    | /payments/:id         | Retrieve a payment           |
| POST   | /payments/:id/reverse | Reverse a payment            |

Transaction history supports pagination and date filtering through query parameters:

```text
/payments/history?limit=20&offset=0
```

Date-filtered example:

```text
/payments/history?limit=21&offset=0&from_date=2026-12-01&to_date=2026-12-12
```

## Prerequisites

Install the following tools:

- Go
- Node.js and npm
- Docker Desktop
- Git
- Visual Studio Code (recommended)

## Local Setup

### 1. Clone the repository

```bash
git clone YOUR_GITHUB_REPOSITORY_URL
cd upi-payment-system
```

### 2. Configure environment variables

Copy the example configuration:

Windows PowerShell:

```powershell
Copy-Item .env.example .env
```

Edit `.env` and provide your local database credentials, JWT secret and SMTP configuration.

The JWT secret must contain at least 32 bytes.

Never commit your actual `.env` file.

### 3. Start PostgreSQL and the Go API

```bash
docker compose up --build -d
```

Check the containers:

```bash
docker compose ps
```

The API is available at:

```text
http://localhost:8080
```

The PostgreSQL database is exposed locally on port `5433`.

### 4. Start the React frontend

Open another terminal:

```powershell
cd frontend
npm install
npm run dev
```

Open:

```text
http://localhost:5173
```

## Development Commands

### Backend

Run backend tests:

```bash
go test ./...
```

Build backend:

```bash
go build ./...
```

Format Go code:

```bash
gofmt -w ./internal
```

### Frontend

Install dependencies:

```bash
npm install
```

Run development server:

```bash
npm run dev
```

Build frontend:

```bash
npm run build
```

Run lint:

```bash
npm run lint
```

### Docker

Start services:

```bash
docker compose up -d
```

Rebuild services:

```bash
docker compose up --build -d
```

Stop services:

```bash
docker compose down
```

Do not use `docker compose down -v` unless you intentionally want to remove the database volume.

## Security Considerations

- Passwords are stored using bcrypt hashing.
- Protected API routes use JWT authentication.
- Registration OTPs are stored as hashes.
- Sensitive configuration is loaded through environment variables.
- Database operations use parameterized SQL queries.
- Payment balances use integer paise.
- Payment operations include idempotency handling.
- Transaction reversal is protected against duplicate reversal attempts.

This project is intended for local demonstration and learning. Additional security reviews, production infrastructure, payment compliance and integration with authorized payment providers would be required before any real financial use.

## Build Verification

The following checks have been completed during development:

```text
Backend:
go test ./...
go build ./...

Frontend:
npm run build
```

Backend packages currently compile successfully. Automated Go test files are not yet implemented.

## Future Improvements

- Automated unit and integration test coverage.
- Frontend code splitting and bundle optimization.
- Improved monitoring and structured logging.
- Production deployment configuration.
- Additional payment security controls.
- Integration with an authorized payment provider in a compliant environment.

## Author

**Palacholla Suryanarayana**

Project: Just Pay – UPI Payment Application

Backend Development | Go | PostgreSQL | React | Docker | Hexagonal Architecture
