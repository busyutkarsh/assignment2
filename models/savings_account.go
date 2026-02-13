package models

import (
	"time"
)

type SavingsAccount struct {
	ID           uint          `gorm:"primaryKey" json:"id"`
	Balance      float64       `gorm:"column:balance;type:decimal(15,2);default:0" json:"balance"`
	AccountType  string        `gorm:"column:account_type;not null;default:'SAVINGS'" json:"account_type"`
	CreatedAt    time.Time     `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	Customers    []Customer    `gorm:"many2many:customer_accounts;" json:"customers,omitempty"`
	Transactions []Transaction `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"transactions,omitempty"`
}

func (SavingsAccount) TableName() string {
	return "savings_accounts"
}
