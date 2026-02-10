package services

import (
	"errors"
	"fmt"

	"banking-system/config"
	"banking-system/dto"
	"banking-system/models"

	"gorm.io/gorm"
)

type AccountService struct{}

func NewAccountService() *AccountService {
	return &AccountService{}
}

func (as *AccountService) OpenSavingsAccount(req *dto.CreateSavingsAccountRequest) (*dto.SavingsAccountResponse, error) {

	var customer models.Customer
	if err := config.DB.First(&customer, req.CustomerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("customer not found")
		}
		return nil, fmt.Errorf("failed to validate customer: %w", err)
	}

	var existingAccount models.SavingsAccount
	if err := config.DB.Where("customer_id = ?", req.CustomerID).First(&existingAccount).Error; err == nil {
		return nil, errors.New("customer already has a savings account")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to check existing account: %w", err)
	}

	account := models.SavingsAccount{
		CustomerID: req.CustomerID,
		Balance:    0,
	}

	if err := config.DB.Create(&account).Error; err != nil {
		return nil, fmt.Errorf("failed to create savings account: %w", err)
	}

	return &dto.SavingsAccountResponse{
		ID:         account.ID,
		CustomerID: account.CustomerID,
		Balance:    account.Balance,
		CreatedAt:  account.CreatedAt,
	}, nil
}

func (as *AccountService) Deposit(accountID uint, req *dto.DepositRequest) (*dto.SavingsAccountResponse, error) {

	tx := config.DB.Begin()

	var account models.SavingsAccount
	if err := tx.First(&account, accountID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("account not found")
		}
		return nil, fmt.Errorf("failed to retrieve account: %w", err)
	}

	account.Balance += req.Amount
	if err := tx.Model(&account).Update("balance", account.Balance).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to update balance: %w", err)
	}

	transaction := models.Transaction{
		AccountID: accountID,
		Type:      models.DEPOSIT,
		Amount:    req.Amount,
	}
	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to record transaction: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &dto.SavingsAccountResponse{
		ID:         account.ID,
		CustomerID: account.CustomerID,
		Balance:    account.Balance,
		CreatedAt:  account.CreatedAt,
	}, nil
}

func (as *AccountService) Withdraw(accountID uint, req *dto.WithdrawRequest) (*dto.SavingsAccountResponse, error) {

	tx := config.DB.Begin()

	var account models.SavingsAccount
	if err := tx.First(&account, accountID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("account not found")
		}
		return nil, fmt.Errorf("failed to retrieve account: %w", err)
	}

	if account.Balance < req.Amount {
		tx.Rollback()
		return nil, errors.New("insufficient balance")
	}

	account.Balance -= req.Amount
	if err := tx.Model(&account).Update("balance", account.Balance).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to update balance: %w", err)
	}

	transaction := models.Transaction{
		AccountID: accountID,
		Type:      models.WITHDRAW,
		Amount:    req.Amount,
	}
	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to record transaction: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &dto.SavingsAccountResponse{
		ID:         account.ID,
		CustomerID: account.CustomerID,
		Balance:    account.Balance,
		CreatedAt:  account.CreatedAt,
	}, nil
}

func (as *AccountService) GetAccountByID(accountID uint) (*dto.SavingsAccountResponse, error) {
	var account models.SavingsAccount
	if err := config.DB.First(&account, accountID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("account not found")
		}
		return nil, fmt.Errorf("failed to retrieve account: %w", err)
	}

	return &dto.SavingsAccountResponse{
		ID:         account.ID,
		CustomerID: account.CustomerID,
		Balance:    account.Balance,
		CreatedAt:  account.CreatedAt,
	}, nil
}

func (as *AccountService) GetTransactionHistory(accountID uint) ([]dto.TransactionResponse, error) {

	var account models.SavingsAccount
	if err := config.DB.First(&account, accountID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("account not found")
		}
		return nil, fmt.Errorf("failed to validate account: %w", err)
	}

	var transactions []models.Transaction
	if err := config.DB.Where("account_id = ?", accountID).Order("created_at DESC").Find(&transactions).Error; err != nil {
		return nil, fmt.Errorf("failed to retrieve transactions: %w", err)
	}

	var response []dto.TransactionResponse
	for _, t := range transactions {
		response = append(response, dto.TransactionResponse{
			ID:        t.ID,
			AccountID: t.AccountID,
			Type:      string(t.Type),
			Amount:    t.Amount,
			CreatedAt: t.CreatedAt,
		})
	}

	return response, nil
}
