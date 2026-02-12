package models

import (
	"time"
)

type TransactionType string

const (
	DEPOSIT  TransactionType = "DEPOSIT"
	WITHDRAW TransactionType = "WITHDRAW"
)

type Transaction struct {
	ID                      uint            `gorm:"primaryKey" json:"id"`
	AccountID               *uint           `gorm:"column:account_id;index" json:"account_id"`
	LoanID                  *uint           `gorm:"column:loan_id;index" json:"loan_id"`
	Type                    TransactionType `gorm:"column:type;not null" json:"type"`
	TransactionCategory     string          `gorm:"column:transaction_category" json:"transaction_category"`
	Amount                  float64         `gorm:"column:amount;type:decimal(15,2);not null" json:"amount"`
	BalanceAfterTransaction float64         `gorm:"column:balance_after_transaction;type:decimal(15,2)" json:"balance_after_transaction"`
	CreatedAt               time.Time       `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	Account                 *SavingsAccount `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"account,omitempty"`
	Loan                    *Loan           `gorm:"foreignKey:LoanID;constraint:OnDelete:CASCADE" json:"loan,omitempty"`
}

func (Transaction) TableName() string {
	return "transactions"
}
