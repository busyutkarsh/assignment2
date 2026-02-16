package controllers

import (
	"net/http"
	"strconv"

	"banking-system/dto"
	"banking-system/services"

	"github.com/gin-gonic/gin"
)

type CustomerController struct {
	customerService *services.CustomerService
}

func NewCustomerController() *CustomerController {
	return &CustomerController{
		customerService: services.NewCustomerService(),
	}
}

func (cc *CustomerController) RegisterCustomer(c *gin.Context) {
	var req dto.CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid request payload",
			Details: err.Error(),
		})
		return
	}

	customer, err := cc.customerService.RegisterCustomer(&req)
	if err != nil {
		if err.Error() == "branch not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Branch not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to register customer",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse{
		Success: true,
		Message: "Customer registered successfully",
		Data:    customer,
	})
}

func (cc *CustomerController) GetCustomerByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid customer ID",
			Details: err.Error(),
		})
		return
	}

	customer, err := cc.customerService.GetCustomerByID(uint(id))
	if err != nil {
		if err.Error() == "customer not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Customer not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to retrieve customer",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Customer retrieved successfully",
		Data:    customer,
	})
}
func (cc *CustomerController) DeleteCustomer(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "Invalid customer ID",
			Details: err.Error(),
		})
		return
	}

	err = cc.customerService.DeleteCustomer(uint(id))
	if err != nil {
		if err.Error() == "customer not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Message: "Customer not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "Failed to delete customer",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Customer deleted successfully",
	})
}
