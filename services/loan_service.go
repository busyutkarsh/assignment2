package services

import (
	"errors"
	"fmt"
	"time"

	"banking-system/config"
	"banking-system/dto"
	"banking-system/models"

	"gorm.io/gorm"
)

type LoanService struct{}

func NewLoanService() *LoanService {
	return &LoanService{}
}

func (ls *LoanService) TakeLoan(req *dto.TakeLoanRequest) (*dto.LoanResponse, error) {

	var customer models.Customer
	if err := config.DB.First(&customer, req.CustomerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("customer not found")
		}
		return nil, fmt.Errorf("failed to validate customer: %w", err)
	}

	interestRate := req.InterestRate
	if interestRate == 0 {
		interestRate = 12.0
	}

	totalPayableAmount := req.PrincipalAmount + (req.PrincipalAmount * interestRate / 100)

	loan := models.Loan{
		CustomerID:         req.CustomerID,
		LoanType:           req.LoanType,
		PrincipalAmount:    req.PrincipalAmount,
		InterestRate:       interestRate,
		TotalPayableAmount: totalPayableAmount,
		PendingAmount:      totalPayableAmount,
		StartDate:          time.Now(),
		Status:             models.ACTIVE,
	}

	if err := config.DB.Create(&loan).Error; err != nil {
		return nil, fmt.Errorf("failed to create loan: %w", err)
	}

	return &dto.LoanResponse{
		ID:                 loan.ID,
		CustomerID:         loan.CustomerID,
		LoanType:           loan.LoanType,
		PrincipalAmount:    loan.PrincipalAmount,
		InterestRate:       loan.InterestRate,
		TotalPayableAmount: loan.TotalPayableAmount,
		PendingAmount:      loan.PendingAmount,
		StartDate:          loan.StartDate,
		EndDate:            loan.EndDate,
		Status:             string(loan.Status),
		CreatedAt:          loan.CreatedAt,
	}, nil
}

func (ls *LoanService) GetLoanByID(loanID uint) (*dto.LoanResponse, error) {
	var loan models.Loan
	if err := config.DB.Preload("Payments").First(&loan, loanID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("loan not found")
		}
		return nil, fmt.Errorf("failed to retrieve loan: %w", err)
	}

	response := &dto.LoanResponse{
		ID:                 loan.ID,
		CustomerID:         loan.CustomerID,
		LoanType:           loan.LoanType,
		PrincipalAmount:    loan.PrincipalAmount,
		InterestRate:       loan.InterestRate,
		TotalPayableAmount: loan.TotalPayableAmount,
		PendingAmount:      loan.PendingAmount,
		StartDate:          loan.StartDate,
		EndDate:            loan.EndDate,
		Status:             string(loan.Status),
		CreatedAt:          loan.CreatedAt,
	}

	for _, payment := range loan.Payments {
		response.Payments = append(response.Payments, dto.LoanPaymentResponse{
			ID:            payment.ID,
			LoanID:        payment.LoanID,
			TransactionID: payment.TransactionID,
			Amount:        payment.Amount,
			PaymentDate:   payment.PaymentDate,
			CreatedAt:     payment.CreatedAt,
		})
	}

	return response, nil
}

func (ls *LoanService) RepayLoan(loanID uint, req *dto.RepayLoanRequest) (*dto.LoanResponse, error) {

	tx := config.DB.Begin()

	var loan models.Loan
	if err := tx.First(&loan, loanID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("loan not found")
		}
		return nil, fmt.Errorf("failed to retrieve loan: %w", err)
	}

	if loan.Status != models.ACTIVE {
		tx.Rollback()
		return nil, errors.New("loan is not active")
	}

	if req.Amount <= 0 {
		tx.Rollback()
		return nil, errors.New("payment amount must be greater than 0")
	}

	loan.PendingAmount -= req.Amount

	if loan.PendingAmount < 0 {
		tx.Rollback()
		return nil, errors.New("payment amount exceeds pending loan amount")
	}

	if loan.PendingAmount == 0 {
		loan.Status = models.CLOSED
		now := time.Now()
		loan.EndDate = &now
	}

	updateData := map[string]interface{}{
		"pending_amount": loan.PendingAmount,
		"status":         loan.Status,
		"end_date":       loan.EndDate,
	}

	if err := tx.Model(&loan).Updates(updateData).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to update loan: %w", err)
	}

	loanIDPtr := loanID
	transaction := models.Transaction{
		LoanID:              &loanIDPtr,
		Type:                models.WITHDRAW,
		TransactionCategory: "LOAN_PAYMENT",
		Amount:              req.Amount,
	}
	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	transactionID := transaction.ID
	payment := models.LoanPayment{
		LoanID:        loanID,
		TransactionID: &transactionID,
		Amount:        req.Amount,
		PaymentDate:   time.Now(),
	}
	if err := tx.Create(&payment).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to record payment: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &dto.LoanResponse{
		ID:                 loan.ID,
		CustomerID:         loan.CustomerID,
		LoanType:           loan.LoanType,
		PrincipalAmount:    loan.PrincipalAmount,
		InterestRate:       loan.InterestRate,
		TotalPayableAmount: loan.TotalPayableAmount,
		PendingAmount:      loan.PendingAmount,
		StartDate:          loan.StartDate,
		EndDate:            loan.EndDate,
		Status:             string(loan.Status),
		CreatedAt:          loan.CreatedAt,
	}, nil
}

func (ls *LoanService) CalculateInterest(loanID uint) (*dto.LoanInterestResponse, error) {
	var loan models.Loan
	if err := config.DB.First(&loan, loanID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("loan not found")
		}
		return nil, fmt.Errorf("failed to retrieve loan: %w", err)
	}

	if loan.Status == models.CLOSED {
		return &dto.LoanInterestResponse{
			LoanID:          loan.ID,
			PendingAmount:   0,
			InterestRate:    loan.InterestRate,
			YearlyInterest:  0,
			MonthlyInterest: 0,
		}, nil
	}

	yearlyInterest := (loan.PendingAmount * loan.InterestRate) / 100.0
	monthlyInterest := yearlyInterest / 12.0

	return &dto.LoanInterestResponse{
		LoanID:          loan.ID,
		PendingAmount:   loan.PendingAmount,
		InterestRate:    loan.InterestRate,
		YearlyInterest:  yearlyInterest,
		MonthlyInterest: monthlyInterest,
	}, nil
}
func (ls *LoanService) DeleteLoan(loanID uint) error {
	var loan models.Loan
	if err := config.DB.First(&loan, loanID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("loan not found")
		}
		return fmt.Errorf("failed to retrieve loan: %w", err)
	}

	if err := config.DB.Delete(&loan).Error; err != nil {
		return fmt.Errorf("failed to delete loan: %w", err)
	}

	return nil
}
