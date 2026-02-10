package controllers

import (
	"net/http"
	"strconv"

	"banking-system/dto"
	"banking-system/services"

	"github.com/gin-gonic/gin"
)

type AccountController struct {
	accountService *services.AccountService
}

func NewAccountController() *AccountController {
	return &AccountController{
		accountService: services.NewAccountService(),
	}
}

func (ac *AccountController) OpenSavingsAccount(c *gin.Context) {
	var req dto.CreateSavingsAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid request payload",
			Details: err.Error(),
		})
		return
	}

	account, err := ac.accountService.OpenSavingsAccount(&req)
	if err != nil {
		if err.Error() == "customer not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Customer not found",
			})
			return
		}
		if err.Error() == "customer already has a savings account" {
			c.JSON(http.StatusConflict, dto.ErrorResponse{
				Message: "Customer already has a savings account",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to open savings account",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse{
		Success: true,
		Message: "Savings account opened successfully",
		Data:    account,
	})
}

func (ac *AccountController) GetAccountByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid account ID",
			Details: err.Error(),
		})
		return
	}

	account, err := ac.accountService.GetAccountByID(uint(id))
	if err != nil {
		if err.Error() == "account not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Account not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to retrieve account",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Account retrieved successfully",
		Data:    account,
	})
}

func (ac *AccountController) Deposit(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid account ID",
			Details: err.Error(),
		})
		return
	}

	var req dto.DepositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid request payload",
			Details: err.Error(),
		})
		return
	}

	account, err := ac.accountService.Deposit(uint(id), &req)
	if err != nil {
		if err.Error() == "account not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Account not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to deposit money",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Money deposited successfully",
		Data:    account,
	})
}

func (ac *AccountController) Withdraw(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid account ID",
			Details: err.Error(),
		})
		return
	}

	var req dto.WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid request payload",
			Details: err.Error(),
		})
		return
	}

	account, err := ac.accountService.Withdraw(uint(id), &req)
	if err != nil {
		if err.Error() == "account not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Account not found",
			})
			return
		}
		if err.Error() == "insufficient balance" {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Message: "Insufficient balance",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to withdraw money",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Money withdrawn successfully",
		Data:    account,
	})
}

func (ac *AccountController) GetTransactionHistory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid account ID",
			Details: err.Error(),
		})
		return
	}

	transactions, err := ac.accountService.GetTransactionHistory(uint(id))
	if err != nil {
		if err.Error() == "account not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Account not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to retrieve transaction history",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Transactions retrieved successfully",
		Data:    transactions,
	})
}
