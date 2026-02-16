package services

import (
	"errors"
	"fmt"

	"banking-system/config"
	"banking-system/dto"
	"banking-system/models"

	"gorm.io/gorm"
)

type CustomerService struct{}

func NewCustomerService() *CustomerService {
	return &CustomerService{}
}

func (cs *CustomerService) RegisterCustomer(req *dto.CreateCustomerRequest) (*dto.CustomerResponse, error) {

	var branch models.Branch
	if err := config.DB.First(&branch, req.BranchID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("branch not found")
		}
		return nil, fmt.Errorf("failed to validate branch: %w", err)
	}

	customer := models.Customer{
		BranchID: req.BranchID,
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
	}

	if err := config.DB.Create(&customer).Error; err != nil {
		return nil, fmt.Errorf("failed to create customer: %w", err)
	}

	return &dto.CustomerResponse{
		ID:        customer.ID,
		BranchID:  customer.BranchID,
		Name:      customer.Name,
		Email:     customer.Email,
		Phone:     customer.Phone,
		CreatedAt: customer.CreatedAt,
	}, nil
}

func (cs *CustomerService) GetCustomerByID(customerID uint) (*dto.CustomerResponse, error) {
	var customer models.Customer
	if err := config.DB.Preload("Accounts").Preload("Loans").First(&customer, customerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("customer not found")
		}
		return nil, fmt.Errorf("failed to retrieve customer: %w", err)
	}

	response := &dto.CustomerResponse{
		ID:        customer.ID,
		BranchID:  customer.BranchID,
		Name:      customer.Name,
		Email:     customer.Email,
		Phone:     customer.Phone,
		CreatedAt: customer.CreatedAt,
	}

	if len(customer.Accounts) > 0 {
		response.Accounts = make([]dto.SavingsAccountResponse, len(customer.Accounts))
		for i, account := range customer.Accounts {
			response.Accounts[i] = dto.SavingsAccountResponse{
				ID:          account.ID,
				Balance:     account.Balance,
				AccountType: account.AccountType,
				CreatedAt:   account.CreatedAt,
			}
		}
	}

	if len(customer.Loans) > 0 {
		response.Loans = make([]dto.LoanResponse, len(customer.Loans))
		for i, loan := range customer.Loans {
			response.Loans[i] = dto.LoanResponse{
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
		}
	}

	return response, nil
}
func (cs *CustomerService) DeleteCustomer(customerID uint) error {
	var customer models.Customer
	if err := config.DB.First(&customer, customerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("customer not found")
		}
		return fmt.Errorf("failed to retrieve customer: %w", err)
	}

	if err := config.DB.Delete(&customer).Error; err != nil {
		return fmt.Errorf("failed to delete customer: %w", err)
	}

	return nil
}
