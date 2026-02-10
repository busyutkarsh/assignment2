# Banking System Backend

A banking system backend built with Go, Gin, GORM, and PostgreSQL.

## List Of Features

- Multi-bank & multi-branch support
- Customer registration & management
- Savings accounts with deposits & withdrawals
- Loan management with multiple loan types
- Transaction history tracking
- Loan interest calculation
- Auto-close loans when fully repaid
- RESTful API with proper HTTP status codes
- Database transactions for atomicity

## Quick Start

### Setup

1. **Install dependencies**
```bash
go mod download
```

2. **Run Server**
```bash
go run cmd/main.go
```

Server runs on `http://localhost:8080`



## 🔌 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/banks` | Create bank |
| GET | `/banks/{id}` | Get bank with branches |
| POST | `/branches` | Create branch |
| POST | `/customers` | Register customer |
| GET | `/customers/{id}` | Get customer profile |
| POST | `/accounts/savings` | Open savings account |
| GET | `/accounts/{id}` | Get account balance |
| POST | `/accounts/{id}/deposit` | Deposit money |
| POST | `/accounts/{id}/withdraw` | Withdraw money |
| GET | `/accounts/{id}/transactions` | Get transaction history |
| POST | `/loans` | Take a loan |
| GET | `/loans/{id}` | Get loan details |
| POST | `/loans/{id}/repay` | Repay loan |
| GET | `/loans/{id}/interest` | Calculate interest |

##  Example Request

**Create Branch:**
```
POST http://localhost:8080/branches
Content-Type: application/json

{
  "bank_id": 1,
  "name": "Delhi Branch",
  "address": "123 Main Street"
}
```
