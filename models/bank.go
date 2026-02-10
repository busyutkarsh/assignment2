package models

import (
	"time"
)

type Bank struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"column:name;not null;unique" json:"name"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	Branches  []Branch  `gorm:"foreignKey:BankID;constraint:OnDelete:CASCADE" json:"branches,omitempty"`
}

func (Bank) TableName() string {
	return "banks"
}
