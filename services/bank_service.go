package services

import (
	"errors"
	"fmt"

	"banking-system/config"
	"banking-system/dto"
	"banking-system/models"

	"gorm.io/gorm"
)

type BankService struct{}

func NewBankService() *BankService {
	return &BankService{}
}

func (bs *BankService) CreateBank(req *dto.CreateBankRequest) (*dto.BankResponse, error) {
	bank := models.Bank{
		Name: req.Name,
	}

	if err := config.DB.Create(&bank).Error; err != nil {
		return nil, fmt.Errorf("failed to create bank: %w", err)
	}

	return &dto.BankResponse{
		ID:        bank.ID,
		Name:      bank.Name,
		CreatedAt: bank.CreatedAt,
	}, nil
}

func (bs *BankService) CreateBranch(req *dto.CreateBranchRequest) (*dto.BranchResponse, error) {

	var bank models.Bank
	if err := config.DB.First(&bank, req.BankID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("bank not found")
		}
		return nil, fmt.Errorf("failed to validate bank: %w", err)
	}

	branch := models.Branch{
		BankID:  req.BankID,
		Name:    req.Name,
		Address: req.Address,
	}

	if err := config.DB.Create(&branch).Error; err != nil {
		return nil, fmt.Errorf("failed to create branch: %w", err)
	}

	return &dto.BranchResponse{
		ID:        branch.ID,
		BankID:    branch.BankID,
		Name:      branch.Name,
		Address:   branch.Address,
		CreatedAt: branch.CreatedAt,
	}, nil
}

func (bs *BankService) GetBankByID(bankID uint) (*dto.BankResponse, error) {
	var bank models.Bank
	if err := config.DB.Preload("Branches").First(&bank, bankID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("bank not found")
		}
		return nil, fmt.Errorf("failed to retrieve bank: %w", err)
	}

	response := &dto.BankResponse{
		ID:        bank.ID,
		Name:      bank.Name,
		CreatedAt: bank.CreatedAt,
	}

	for _, branch := range bank.Branches {
		response.Branches = append(response.Branches, dto.BranchResponse{
			ID:        branch.ID,
			BankID:    branch.BankID,
			Name:      branch.Name,
			Address:   branch.Address,
			CreatedAt: branch.CreatedAt,
		})
	}

	return response, nil
}
func (bs *BankService) DeleteBank(bankID uint) error {
	var bank models.Bank
	if err := config.DB.First(&bank, bankID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("bank not found")
		}
		return fmt.Errorf("failed to retrieve bank: %w", err)
	}

	if err := config.DB.Delete(&bank).Error; err != nil {
		return fmt.Errorf("failed to delete bank: %w", err)
	}

	return nil
}

func (bs *BankService) DeleteBranch(branchID uint) error {
	var branch models.Branch
	if err := config.DB.First(&branch, branchID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("branch not found")
		}
		return fmt.Errorf("failed to retrieve branch: %w", err)
	}

	if err := config.DB.Delete(&branch).Error; err != nil {
		return fmt.Errorf("failed to delete branch: %w", err)
	}

	return nil
}
