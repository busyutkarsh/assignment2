# Banking System Backend

A comprehensive banking system backend built with Go, Gin, GORM, and PostgreSQL. Features multi-bank operations, joint accounts, loan management, and complete transaction tracking.

## List Of Features

- **Multi-Bank & Multi-Branch Support** - Manage multiple banks with multiple branches
- **Customer Management** - Register and manage customers across branches
- **Joint Accounts** - Create savings accounts with multiple account holders (primary/joint roles)
- **Break Joint Accounts** - Remove customers from joint accounts to create separate accounts
- **Add Customers to Accounts** - Add new customers to existing accounts for joint access
- **Deposits & Withdrawals** - Full transaction support for savings accounts with balance tracking
- **Loan Management** - Multiple loan types with customizable interest rates
- **Loan Interest Calculation** - Calculate yearly and monthly interest on pending amounts
- **Loan Auto-Close** - Automatically close loans when fully repaid
- **Transaction History** - Complete tracking of all account and loan transactions
- **Loan Payments** - Track all loan repayments with transaction linking
- **RESTful API** - Clean API with proper HTTP status codes and error handling
- **Database Transactions** - ACID compliance for data integrity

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

## API Endpoints

### Banks
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/banks` | Create a new bank |
| GET | `/banks/{id}` | Get bank details with all branches |
| DELETE | `/banks/{id}` | Delete a bank and all its branches |

### Branches
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/branches` | Create branch under a bank |
| DELETE | `/branches/{id}` | Delete a branch |

### Customers
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/customers` | Register new customer in a branch |
| GET | `/customers/{id}` | Get customer profile with accounts and loans |
| DELETE | `/customers/{id}` | Delete a customer |

### Savings Accounts
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/accounts/savings` | Open savings account (single or joint) |
| GET | `/accounts/{id}` | Get account balance and account holders |
| POST | `/accounts/{id}/deposit` | Deposit money to account |
| POST | `/accounts/{id}/withdraw` | Withdraw money from account |
| GET | `/accounts/{id}/transactions` | Get all transactions for account |
| DELETE | `/accounts/{id}/customers/{customer_id}` | Remove customer from joint account (break account) |
| POST | `/accounts/{id}/customers` | Add customer to existing account (create joint account) |

### Loans
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/loans` | Take a new loan |
| GET | `/loans/{id}` | Get loan details and payment history |
| POST | `/loans/{id}/repay` | Make loan repayment |
| GET | `/loans/{id}/interest` | Calculate interest on pending amount |
| DELETE | `/loans/{id}` | Delete a loan |

### Health
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Check server health status |

## 📋 Example Requests

### 1. Create Bank
```json
POST http://localhost:8080/banks
Content-Type: application/json

{
  "name": "State Bank of India"
}
```

### 2. Create Branch
```json
POST http://localhost:8080/branches
Content-Type: application/json

{
  "bank_id": 1,
  "name": "Delhi Branch",
  "address": "123 Main Street, Delhi"
}
```

### 3. Register Customer
```json
POST http://localhost:8080/customers
Content-Type: application/json

{
  "branch_id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "phone": "9876543210"
}
```

### 4. Open Savings Account (Single Customer)
```json
POST http://localhost:8080/accounts/savings
Content-Type: application/json

{
  "customers": [
    {
      "customer_id": 1,
      "role": "primary_holder"
    }
  ],
  "account_type": "SAVINGS"
}
```

### 5. Open Joint Savings Account (Multiple Customers)
```json
POST http://localhost:8080/accounts/savings
Content-Type: application/json

{
  "customers": [
    {
      "customer_id": 1,
      "role": "primary_holder"
    },
    {
      "customer_id": 2,
      "role": "joint_holder"
    }
  ],
  "account_type": "SAVINGS"
}
```

### 6. Deposit Money
```json
POST http://localhost:8080/accounts/1/deposit
Content-Type: application/json

{
  "amount": 5000.00
}
```

### 7. Withdraw Money
```json
POST http://localhost:8080/accounts/1/withdraw
Content-Type: application/json

{
  "amount": 1000.00
}
```

### 8. Get Account Transactions
```
GET http://localhost:8080/accounts/1/transactions
```

### 9. Take a Loan
```json
POST http://localhost:8080/loans
Content-Type: application/json

{
  "customer_id": 1,
  "loan_type": "PERSONAL",
  "principal_amount": 100000.00,
  "interest_rate": 12.5
}
```

### 10. Repay Loan
```json
POST http://localhost:8080/loans/1/repay
Content-Type: application/json

{
  "amount": 10000.00
}
```

### 11. Get Loan Interest
```
GET http://localhost:8080/loans/1/interest
```

### 12. Add Customer to Account (Create Joint Account)
```json
POST http://localhost:8080/accounts/1/customers
Content-Type: application/json

{
  "customer_id": 2,
  "role": "joint_holder"
}
```
**Response:** Updated account with all customers including the new one

### 13. Remove Customer from Account (Break Joint Account)
```
DELETE http://localhost:8080/accounts/1/customers/2
```
**Response:** Updated account with remaining customers (cannot remove last customer)

### 14. Delete Bank
```
DELETE http://localhost:8080/banks/1
```

### 15. Delete Branch
```
DELETE http://localhost:8080/branches/1
```

### 16. Delete Customer
```
DELETE http://localhost:8080/customers/1
```

### 17. Delete Loan
```
DELETE http://localhost:8080/loans/1
```

## Database Schema

### Entity Relationships
- **Bank** (1) ──→ (many) **Branch**
- **Branch** (1) ──→ (many) **Customer**
- **Customer** (many) ←→ (many) **SavingsAccount** (via CustomerAccount junction table)
- **Customer** (1) ──→ (many) **Loan**
- **Loan** (1) ──→ (many) **LoanPayment**
- **Loan** (1) ──→ (many) **Transaction**
- **SavingsAccount** (1) ──→ (many) **Transaction**

### Transaction Types
- `DEPOSIT` - Money deposited to account
- `WITHDRAW` - Money withdrawn from account

### Account Roles
- `primary_holder` - Main account owner
- `joint_holder` - Joint account holder

### Loan Status
- `ACTIVE` - Loan is active with pending amount
- `CLOSED` - Loan fully repaid

## Technology Stack

- **Language**: Go 1.23
- **Framework**: Gin (HTTP)
- **Database**: PostgreSQL
- **ORM**: GORM
- **Validation**: Gin bindings

## Response Format

All API responses follow a consistent JSON format:

**Success Response:**
```json
{
  "success": true,
  "message": "Operation successful",
  "data": { /* response data */ }
}
```

**Error Response:**
```json
{
  "message": "Error message",
  "code": "ERROR_CODE",
  "details": "Error details"
}
```

## Important Notes

- All monetary amounts use decimal(15,2) precision
- Account balance tracked after each transaction
- Loans auto-close when pending amount reaches 0
- Joint accounts support multiple customers with different roles
- Database transactions ensure ACID compliance for all operations
- **Cascading Deletes**: Deleting a bank deletes all branches; deleting a branch deletes all customers; deleting a customer deletes all their accounts and loans
- All delete operations return proper HTTP status codes and messages
- Proper validation ensures data integrity before deletion
- **Joint Account Management**: 
  - Cannot remove the last customer from a joint account (must delete the account instead)
  - Can add customers to existing accounts to create joint access
  - Each customer has a defined role (primary_holder or joint_holder)
  - All customers in a joint account share the same balance