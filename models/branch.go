package models

import (
	"time"
)

type Branch struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	BankID    uint       `gorm:"column:bank_id;not null;index" json:"bank_id"`
	Name      string     `gorm:"column:name;not null" json:"name"`
	Address   string     `gorm:"column:address;not null" json:"address"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	Bank      Bank       `gorm:"foreignKey:BankID;constraint:OnDelete:CASCADE" json:"bank,omitempty"`
	Customers []Customer `gorm:"foreignKey:BranchID;constraint:OnDelete:CASCADE" json:"customers,omitempty"`
}

// TableName specifies the table name for Branch model
func (Branch) TableName() string {
	return "branches"
}
