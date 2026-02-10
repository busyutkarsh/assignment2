package controllers

import (
	"net/http"

	"banking-system/dto"
	"banking-system/services"

	"github.com/gin-gonic/gin"
)

type BankController struct {
	bankService *services.BankService
}

func NewBankController() *BankController {
	return &BankController{
		bankService: services.NewBankService(),
	}
}

func (bc *BankController) CreateBank(c *gin.Context) {
	var req dto.CreateBankRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid request payload",
			Details: err.Error(),
		})
		return
	}

	bank, err := bc.bankService.CreateBank(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to create bank",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse{
		Success: true,
		Message: "Bank created successfully",
		Data:    bank,
	})
}

// GetBankByID retrieves bank details
// @Summary Get bank details
// @Description Retrieve a bank with all its branches
// @Produce json
// @Param id path int true "Bank ID"
// @Success 200 {object} dto.SuccessResponse
// @Failure 404 {object} dto.ErrorResponse
// @Router /banks/{id} [get]
func (bc *BankController) GetBankByID(c *gin.Context) {
	var req struct {
		ID uint `uri:"id" binding:"required"`
	}

	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid bank ID",
			Details: err.Error(),
		})
		return
	}

	bank, err := bc.bankService.GetBankByID(req.ID)
	if err != nil {
		if err.Error() == "bank not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Bank not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to retrieve bank",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Bank retrieved successfully",
		Data:    bank,
	})
}

func (bc *BankController) CreateBranch(c *gin.Context) {
	var req dto.CreateBranchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid request payload",
			Details: err.Error(),
		})
		return
	}

	branch, err := bc.bankService.CreateBranch(&req)
	if err != nil {
		if err.Error() == "bank not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Bank not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to create branch",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse{
		Success: true,
		Message: "Branch created successfully",
		Data:    branch,
	})
}
