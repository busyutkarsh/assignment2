package routes

import (
	"banking-system/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	bankController := controllers.NewBankController()
	customerController := controllers.NewCustomerController()
	accountController := controllers.NewAccountController()
	loanController := controllers.NewLoanController()

	bankGroup := router.Group("/banks")
	{
		bankGroup.POST("", bankController.CreateBank)
		bankGroup.GET("/:id", bankController.GetBankByID)
		bankGroup.DELETE("/:id", bankController.DeleteBank)
	}

	branchGroup := router.Group("/branches")
	{
		branchGroup.POST("", bankController.CreateBranch)
		branchGroup.DELETE("/:id", bankController.DeleteBranch)
	}

	customerGroup := router.Group("/customers")
	{
		customerGroup.POST("", customerController.RegisterCustomer)
		customerGroup.GET("/:id", customerController.GetCustomerByID)
		customerGroup.DELETE("/:id", customerController.DeleteCustomer)
	}

	accountGroup := router.Group("/accounts")
	{
		accountGroup.POST("/savings", accountController.OpenSavingsAccount)
		accountGroup.GET("/:id", accountController.GetAccountByID)
		accountGroup.POST("/:id/deposit", accountController.Deposit)
		accountGroup.POST("/:id/withdraw", accountController.Withdraw)
		accountGroup.GET("/:id/transactions", accountController.GetTransactionHistory)
		accountGroup.DELETE("/:id/customers/:customer_id", accountController.RemoveCustomerFromAccount)
		accountGroup.POST("/:id/customers", accountController.AddCustomerToAccount)
	}

	loanGroup := router.Group("/loans")
	{
		loanGroup.POST("", loanController.TakeLoan)
		loanGroup.GET("/:id", loanController.GetLoanByID)
		loanGroup.POST("/:id/repay", loanController.RepayLoan)
		loanGroup.GET("/:id/interest", loanController.GetLoanInterest)
		loanGroup.DELETE("/:id", loanController.DeleteLoan)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
		})
	})
}
