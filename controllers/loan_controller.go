package controllers

import (
	"net/http"
	"strconv"

	"banking-system/dto"
	"banking-system/services"

	"github.com/gin-gonic/gin"
)

type LoanController struct {
	loanService *services.LoanService
}

func NewLoanController() *LoanController {
	return &LoanController{
		loanService: services.NewLoanService(),
	}
}

func (lc *LoanController) TakeLoan(c *gin.Context) {
	var req dto.TakeLoanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid request payload",
			Details: err.Error(),
		})
		return
	}

	loan, err := lc.loanService.TakeLoan(&req)
	if err != nil {
		if err.Error() == "customer not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Customer not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to create loan",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse{
		Success: true,
		Message: "Loan created successfully",
		Data:    loan,
	})
}

func (lc *LoanController) GetLoanByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid loan ID",
			Details: err.Error(),
		})
		return
	}

	loan, err := lc.loanService.GetLoanByID(uint(id))
	if err != nil {
		if err.Error() == "loan not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Loan not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to retrieve loan",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Loan retrieved successfully",
		Data:    loan,
	})
}

func (lc *LoanController) RepayLoan(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid loan ID",
			Details: err.Error(),
		})
		return
	}

	var req dto.RepayLoanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid request payload",
			Details: err.Error(),
		})
		return
	}

	loan, err := lc.loanService.RepayLoan(uint(id), &req)
	if err != nil {
		if err.Error() == "loan not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Loan not found",
			})
			return
		}
		if err.Error() == "loan is not active" {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Message: "Loan is not active",
			})
			return
		}
		if err.Error() == "payment amount exceeds pending loan amount" {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Message: "Payment amount exceeds pending loan amount",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to repay loan",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Loan repaid successfully",
		Data:    loan,
	})
}

func (lc *LoanController) GetLoanInterest(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid loan ID",
			Details: err.Error(),
		})
		return
	}

	interest, err := lc.loanService.CalculateInterest(uint(id))
	if err != nil {
		if err.Error() == "loan not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Loan not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to calculate interest",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Interest calculated successfully",
		Data:    interest,
	})
}
func (lc *LoanController) DeleteLoan(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid loan ID",
			Details: err.Error(),
		})
		return
	}

	err = lc.loanService.DeleteLoan(uint(id))
	if err != nil {
		if err.Error() == "loan not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Loan not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to delete loan",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Loan deleted successfully",
	})
}
