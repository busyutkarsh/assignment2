package models

import (
	"time"
)

type CustomerAccountRole string

const (
	PRIMARY_HOLDER CustomerAccountRole = "primary_holder"
	JOINT_HOLDER   CustomerAccountRole = "joint_holder"
)

type CustomerAccount struct {
	ID         uint                `gorm:"primaryKey" json:"id"`
	CustomerID uint                `gorm:"column:customer_id;not null;index" json:"customer_id"`
	AccountID  uint                `gorm:"column:account_id;not null;index" json:"account_id"`
	Role       CustomerAccountRole `gorm:"column:role;not null" json:"role"`
	CreatedAt  time.Time           `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	Customer   Customer            `gorm:"foreignKey:CustomerID;constraint:OnDelete:CASCADE" json:"customer,omitempty"`
	Account    SavingsAccount      `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"account,omitempty"`
}

func (CustomerAccount) TableName() string {
	return "customer_accounts"
}
