package models

import (
	"time"
)

type Customer struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	BranchID  uint            `gorm:"column:branch_id;not null;index" json:"branch_id"`
	Name      string          `gorm:"column:name;not null" json:"name"`
	Email     string          `gorm:"column:email;not null;unique" json:"email"`
	Phone     string          `gorm:"column:phone;not null" json:"phone"`
	CreatedAt time.Time       `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	Branch    Branch          `gorm:"foreignKey:BranchID;constraint:OnDelete:CASCADE" json:"branch,omitempty"`
	Account   *SavingsAccount `gorm:"foreignKey:CustomerID;constraint:OnDelete:CASCADE" json:"account,omitempty"`
	Loans     []Loan          `gorm:"foreignKey:CustomerID;constraint:OnDelete:CASCADE" json:"loans,omitempty"`
}

func (Customer) TableName() string {
	return "customers"
}
