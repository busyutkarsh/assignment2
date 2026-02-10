package models

import (
	"time"
)

type SavingsAccount struct {
	ID           uint          `gorm:"primaryKey" json:"id"`
	CustomerID   uint          `gorm:"column:customer_id;not null;unique;index" json:"customer_id"`
	Balance      float64       `gorm:"column:balance;type:decimal(15,2);default:0" json:"balance"`
	CreatedAt    time.Time     `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	Customer     Customer      `gorm:"foreignKey:CustomerID;constraint:OnDelete:CASCADE" json:"customer,omitempty"`
	Transactions []Transaction `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"transactions,omitempty"`
}

func (SavingsAccount) TableName() string {
	return "savings_accounts"
}
