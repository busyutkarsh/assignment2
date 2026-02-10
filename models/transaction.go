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
	ID        uint            `gorm:"primaryKey" json:"id"`
	AccountID uint            `gorm:"column:account_id;not null;index" json:"account_id"`
	Type      TransactionType `gorm:"column:type;not null" json:"type"`
	Amount    float64         `gorm:"column:amount;type:decimal(15,2);not null" json:"amount"`
	CreatedAt time.Time       `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	Account   SavingsAccount  `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"account,omitempty"`
}

func (Transaction) TableName() string {
	return "transactions"
}
