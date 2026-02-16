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

	for _, customerInput := range req.Customers {
		var customer models.Customer
		if err := config.DB.First(&customer, customerInput.CustomerID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("customer with ID %d not found", customerInput.CustomerID)
			}
			return nil, fmt.Errorf("failed to validate customer: %w", err)
		}
	}

	tx := config.DB.Begin()

	account := models.SavingsAccount{
		Balance:     0,
		AccountType: req.AccountType,
	}

	if err := tx.Create(&account).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create savings account: %w", err)
	}

	var customerInfos []dto.CustomerAccountInfo
	for _, customerInput := range req.Customers {
		customerAccount := models.CustomerAccount{
			CustomerID: customerInput.CustomerID,
			AccountID:  account.ID,
			Role:       models.CustomerAccountRole(customerInput.Role),
		}

		if err := tx.Create(&customerAccount).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to link customer to account: %w", err)
		}

		// Fetch customer details for response
		var customer models.Customer
		if err := tx.First(&customer, customerInput.CustomerID).Error; err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("customer not found during account creation")
			}
			return nil, fmt.Errorf("failed to fetch customer details: %w", err)
		}

		customerInfos = append(customerInfos, dto.CustomerAccountInfo{
			CustomerID:   customer.ID,
			CustomerName: customer.Name,
			Role:         customerInput.Role,
		})
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &dto.SavingsAccountResponse{
		ID:          account.ID,
		Balance:     account.Balance,
		AccountType: account.AccountType,
		CreatedAt:   account.CreatedAt,
		Customers:   customerInfos,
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
	balanceAfter := account.Balance

	if err := tx.Model(&account).Update("balance", account.Balance).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to update balance: %w", err)
	}

	transaction := models.Transaction{
		AccountID:               &accountID,
		Type:                    models.DEPOSIT,
		TransactionCategory:     "DEPOSIT",
		Amount:                  req.Amount,
		BalanceAfterTransaction: balanceAfter,
	}
	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to record transaction: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Load customers for response
	var customerAccounts []models.CustomerAccount
	var customerInfos []dto.CustomerAccountInfo
	if err := config.DB.Preload("Customer").Where("account_id = ?", accountID).Find(&customerAccounts).Error; err != nil {
		// Log error but don't fail - return account with empty customer list
		fmt.Printf("warning: failed to load customer accounts for deposit response: %v\n", err)
	} else {
		for _, ca := range customerAccounts {
			customerInfos = append(customerInfos, dto.CustomerAccountInfo{
				CustomerID:   ca.CustomerID,
				CustomerName: ca.Customer.Name,
				Role:         string(ca.Role),
			})
		}
	}

	return &dto.SavingsAccountResponse{
		ID:          account.ID,
		Balance:     account.Balance,
		AccountType: account.AccountType,
		CreatedAt:   account.CreatedAt,
		Customers:   customerInfos,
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
	balanceAfter := account.Balance

	if err := tx.Model(&account).Update("balance", account.Balance).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to update balance: %w", err)
	}

	transaction := models.Transaction{
		AccountID:               &accountID,
		Type:                    models.WITHDRAW,
		TransactionCategory:     "WITHDRAWAL",
		Amount:                  req.Amount,
		BalanceAfterTransaction: balanceAfter,
	}
	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to record transaction: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Load customers for response
	var customerAccounts []models.CustomerAccount
	var customerInfos []dto.CustomerAccountInfo
	if err := config.DB.Preload("Customer").Where("account_id = ?", accountID).Find(&customerAccounts).Error; err != nil {
		// Log error but don't fail - return account with empty customer list
		fmt.Printf("warning: failed to load customer accounts for withdrawal response: %v\n", err)
	} else {
		for _, ca := range customerAccounts {
			customerInfos = append(customerInfos, dto.CustomerAccountInfo{
				CustomerID:   ca.CustomerID,
				CustomerName: ca.Customer.Name,
				Role:         string(ca.Role),
			})
		}
	}

	return &dto.SavingsAccountResponse{
		ID:          account.ID,
		Balance:     account.Balance,
		AccountType: account.AccountType,
		CreatedAt:   account.CreatedAt,
		Customers:   customerInfos,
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

	var customerAccounts []models.CustomerAccount
	var customerInfos []dto.CustomerAccountInfo
	if err := config.DB.Preload("Customer").Where("account_id = ?", accountID).Find(&customerAccounts).Error; err == nil {
		for _, ca := range customerAccounts {
			customerInfos = append(customerInfos, dto.CustomerAccountInfo{
				CustomerID:   ca.CustomerID,
				CustomerName: ca.Customer.Name,
				Role:         string(ca.Role),
			})
		}
	}

	return &dto.SavingsAccountResponse{
		ID:          account.ID,
		Balance:     account.Balance,
		AccountType: account.AccountType,
		CreatedAt:   account.CreatedAt,
		Customers:   customerInfos,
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
			ID:                      t.ID,
			AccountID:               t.AccountID,
			LoanID:                  t.LoanID,
			Type:                    string(t.Type),
			TransactionCategory:     t.TransactionCategory,
			Amount:                  t.Amount,
			BalanceAfterTransaction: t.BalanceAfterTransaction,
			CreatedAt:               t.CreatedAt,
		})
	}

	return response, nil
}
func (as *AccountService) RemoveCustomerFromAccount(accountID uint, customerID uint) (*dto.SavingsAccountResponse, error) {
	tx := config.DB.Begin()

	// Validate account exists
	var account models.SavingsAccount
	if err := tx.First(&account, accountID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("account not found")
		}
		return nil, fmt.Errorf("failed to retrieve account: %w", err)
	}

	// Check if customer is linked to this account
	var customerAccount models.CustomerAccount
	if err := tx.Where("account_id = ? AND customer_id = ?", accountID, customerID).First(&customerAccount).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("customer is not linked to this account")
		}
		return nil, fmt.Errorf("failed to validate customer-account link: %w", err)
	}

	// Check if this is the only customer (can't remove the last customer)
	var customerCount int64
	if err := tx.Model(&models.CustomerAccount{}).Where("account_id = ?", accountID).Count(&customerCount).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to count customers: %w", err)
	}

	if customerCount <= 1 {
		tx.Rollback()
		return nil, errors.New("cannot remove the last customer from account. delete the account instead")
	}

	// Remove the customer from account
	if err := tx.Delete(&customerAccount).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to remove customer from account: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Load remaining customers for response
	var customerAccounts []models.CustomerAccount
	var customerInfos []dto.CustomerAccountInfo
	if err := config.DB.Preload("Customer").Where("account_id = ?", accountID).Find(&customerAccounts).Error; err != nil {
		fmt.Printf("warning: failed to load customer accounts for response: %v\n", err)
	} else {
		for _, ca := range customerAccounts {
			customerInfos = append(customerInfos, dto.CustomerAccountInfo{
				CustomerID:   ca.CustomerID,
				CustomerName: ca.Customer.Name,
				Role:         string(ca.Role),
			})
		}
	}

	return &dto.SavingsAccountResponse{
		ID:          account.ID,
		Balance:     account.Balance,
		AccountType: account.AccountType,
		CreatedAt:   account.CreatedAt,
		Customers:   customerInfos,
	}, nil
}

func (as *AccountService) AddCustomerToAccount(accountID uint, customerID uint, role string) (*dto.SavingsAccountResponse, error) {
	tx := config.DB.Begin()

	// Validate account exists
	var account models.SavingsAccount
	if err := tx.First(&account, accountID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("account not found")
		}
		return nil, fmt.Errorf("failed to retrieve account: %w", err)
	}

	// Validate customer exists
	var customer models.Customer
	if err := tx.First(&customer, customerID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("customer not found")
		}
		return nil, fmt.Errorf("failed to retrieve customer: %w", err)
	}

	// Check if customer is already linked to this account
	var existingLink models.CustomerAccount
	if err := tx.Where("account_id = ? AND customer_id = ?", accountID, customerID).First(&existingLink).Error; err == nil {
		tx.Rollback()
		return nil, errors.New("customer is already linked to this account")
	}

	// Add customer to account
	customerAccount := models.CustomerAccount{
		CustomerID: customerID,
		AccountID:  accountID,
		Role:       models.CustomerAccountRole(role),
	}

	if err := tx.Create(&customerAccount).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to link customer to account: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Load all customers for response
	var customerAccounts []models.CustomerAccount
	var customerInfos []dto.CustomerAccountInfo
	if err := config.DB.Preload("Customer").Where("account_id = ?", accountID).Find(&customerAccounts).Error; err != nil {
		fmt.Printf("warning: failed to load customer accounts for response: %v\n", err)
	} else {
		for _, ca := range customerAccounts {
			customerInfos = append(customerInfos, dto.CustomerAccountInfo{
				CustomerID:   ca.CustomerID,
				CustomerName: ca.Customer.Name,
				Role:         string(ca.Role),
			})
		}
	}

	return &dto.SavingsAccountResponse{
		ID:          account.ID,
		Balance:     account.Balance,
		AccountType: account.AccountType,
		CreatedAt:   account.CreatedAt,
		Customers:   customerInfos,
	}, nil
}
