package models

import (
	"time"
)

type LoanStatus string

const (
	ACTIVE LoanStatus = "ACTIVE"
	CLOSED LoanStatus = "CLOSED"
)

type Loan struct {
	ID                 uint          `gorm:"primaryKey" json:"id"`
	CustomerID         uint          `gorm:"column:customer_id;not null;index" json:"customer_id"`
	LoanType           string        `gorm:"column:loan_type;default:'PERSONAL'" json:"loan_type"`
	PrincipalAmount    float64       `gorm:"column:principal_amount;type:decimal(15,2);not null" json:"principal_amount"`
	InterestRate       float64       `gorm:"column:interest_rate;type:decimal(5,2);default:12.00" json:"interest_rate"`
	TotalPayableAmount float64       `gorm:"column:total_payable_amount;type:decimal(15,2);default:0" json:"total_payable_amount"`
	PendingAmount      float64       `gorm:"column:pending_amount;type:decimal(15,2);not null" json:"pending_amount"`
	StartDate          time.Time     `gorm:"column:start_date;not null" json:"start_date"`
	EndDate            *time.Time    `gorm:"column:end_date" json:"end_date"`
	Status             LoanStatus    `gorm:"column:status;default:'ACTIVE'" json:"status"`
	CreatedAt          time.Time     `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	Customer           Customer      `gorm:"foreignKey:CustomerID;constraint:OnDelete:CASCADE" json:"customer,omitempty"`
	Payments           []LoanPayment `gorm:"foreignKey:LoanID;constraint:OnDelete:CASCADE" json:"payments,omitempty"`
	Transactions       []Transaction `gorm:"foreignKey:LoanID;constraint:OnDelete:CASCADE" json:"transactions,omitempty"`
}

func (Loan) TableName() string {
	return "loans"
}
