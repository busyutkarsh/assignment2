package dto

import "time"

type CreateBankRequest struct {
	Name string `json:"name" binding:"required,min=3"`
}

type CreateBranchRequest struct {
	BankID  uint   `json:"bank_id" binding:"required"`
	Name    string `json:"name" binding:"required,min=3"`
	Address string `json:"address" binding:"required,min=5"`
}

type CreateCustomerRequest struct {
	BranchID uint   `json:"branch_id" binding:"required"`
	Name     string `json:"name" binding:"required,min=3"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone" binding:"required,min=10"`
}

type CustomerAccountInput struct {
	CustomerID uint   `json:"customer_id" binding:"required"`
	Role       string `json:"role" binding:"required,oneof=primary_holder joint_holder"`
}

type CreateSavingsAccountRequest struct {
	Customers   []CustomerAccountInput `json:"customers" binding:"required,min=1,dive"`
	AccountType string                 `json:"account_type" binding:"required"`
}

type DepositRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

type WithdrawRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

type TakeLoanRequest struct {
	CustomerID      uint    `json:"customer_id" binding:"required"`
	LoanType        string  `json:"loan_type" binding:"required,min=3"`
	PrincipalAmount float64 `json:"principal_amount" binding:"required,gt=0"`
	InterestRate    float64 `json:"interest_rate" binding:"omitempty,gt=0"`
}

type RepayLoanRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

type BankResponse struct {
	ID        uint             `json:"id"`
	Name      string           `json:"name"`
	CreatedAt time.Time        `json:"created_at"`
	Branches  []BranchResponse `json:"branches,omitempty"`
}

type BranchResponse struct {
	ID        uint      `json:"id"`
	BankID    uint      `json:"bank_id"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	CreatedAt time.Time `json:"created_at"`
}

type CustomerResponse struct {
	ID        uint                     `json:"id"`
	BranchID  uint                     `json:"branch_id"`
	Name      string                   `json:"name"`
	Email     string                   `json:"email"`
	Phone     string                   `json:"phone"`
	CreatedAt time.Time                `json:"created_at"`
	Accounts  []SavingsAccountResponse `json:"accounts,omitempty"`
	Loans     []LoanResponse           `json:"loans,omitempty"`
}

type CustomerAccountInfo struct {
	CustomerID   uint   `json:"customer_id"`
	CustomerName string `json:"customer_name"`
	Role         string `json:"role"`
}

type SavingsAccountResponse struct {
	ID          uint                  `json:"id"`
	Balance     float64               `json:"balance"`
	AccountType string                `json:"account_type"`
	CreatedAt   time.Time             `json:"created_at"`
	Customers   []CustomerAccountInfo `json:"customers,omitempty"`
}

type TransactionResponse struct {
	ID                      uint      `json:"id"`
	AccountID               *uint     `json:"account_id"`
	LoanID                  *uint     `json:"loan_id"`
	Type                    string    `json:"type"`
	TransactionCategory     string    `json:"transaction_category,omitempty"`
	Amount                  float64   `json:"amount"`
	BalanceAfterTransaction float64   `json:"balance_after_transaction,omitempty"`
	CreatedAt               time.Time `json:"created_at"`
}

type LoanResponse struct {
	ID                 uint                  `json:"id"`
	CustomerID         uint                  `json:"customer_id"`
	LoanType           string                `json:"loan_type"`
	PrincipalAmount    float64               `json:"principal_amount"`
	InterestRate       float64               `json:"interest_rate"`
	TotalPayableAmount float64               `json:"total_payable_amount"`
	PendingAmount      float64               `json:"pending_amount"`
	StartDate          time.Time             `json:"start_date"`
	EndDate            *time.Time            `json:"end_date"`
	Status             string                `json:"status"`
	CreatedAt          time.Time             `json:"created_at"`
	Payments           []LoanPaymentResponse `json:"payments,omitempty"`
}

type LoanPaymentResponse struct {
	ID            uint      `json:"id"`
	LoanID        uint      `json:"loan_id"`
	TransactionID *uint     `json:"transaction_id,omitempty"`
	Amount        float64   `json:"amount"`
	PaymentDate   time.Time `json:"payment_date"`
	CreatedAt     time.Time `json:"created_at"`
}

type LoanInterestResponse struct {
	LoanID          uint    `json:"loan_id"`
	PendingAmount   float64 `json:"pending_amount"`
	InterestRate    float64 `json:"interest_rate"`
	YearlyInterest  float64 `json:"yearly_interest"`
	MonthlyInterest float64 `json:"monthly_interest"`
}

type ErrorResponse struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
	Details string `json:"details,omitempty"`
}

type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
