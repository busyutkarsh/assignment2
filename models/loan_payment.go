package models

import (
	"time"
)

type LoanPayment struct {
	ID            uint         `gorm:"primaryKey" json:"id"`
	LoanID        uint         `gorm:"column:loan_id;not null;index" json:"loan_id"`
	TransactionID *uint        `gorm:"column:transaction_id;index" json:"transaction_id,omitempty"`
	Amount        float64      `gorm:"column:amount;type:decimal(15,2);not null" json:"amount"`
	PaymentDate   time.Time    `gorm:"column:payment_date;not null" json:"payment_date"`
	CreatedAt     time.Time    `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	Loan          Loan         `gorm:"foreignKey:LoanID;constraint:OnDelete:CASCADE" json:"loan,omitempty"`
	Transaction   *Transaction `gorm:"foreignKey:TransactionID;constraint:OnDelete:CASCADE" json:"transaction,omitempty"`
}

func (LoanPayment) TableName() string {
	return "loan_payments"
}
