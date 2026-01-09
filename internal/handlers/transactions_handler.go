package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/barretot/go-transactions-validate/internal/dto"
	"github.com/barretot/go-transactions-validate/internal/services"
	"github.com/barretot/go-transactions-validate/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func PostTransactions(c *gin.Context) {

	var dto dto.TransactionsDto

	if err := c.ShouldBindJSON(&dto); err != nil {
		if verrs, ok := err.(validator.ValidationErrors); ok {
			errors := make(map[string]string)
			for _, fieldErr := range verrs {
				errors[fieldErr.Field()] = utils.GetErrorMessage(fieldErr)
			}
			slog.Error("validation request error", "error", err.Error())
			c.JSON(http.StatusBadRequest, gin.H{"status": "denied", "reason": errors})
			return
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Payload inválido"})
		return
	}

	err := services.ValidateTransactions(dto)
	var transactionTypeError = &services.ValidationError{}

	if errors.As(err, &transactionTypeError) {
		slog.Error("validation transaction error", "error", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "denied",
			"reason": err.Error(),
		})
		return
	}

	slog.Info("transactions approved")
	c.JSON(http.StatusOK, gin.H{
		"status": "approved",
	})
}
