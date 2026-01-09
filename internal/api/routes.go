package api

import (
	"github.com/barretot/go-transactions-validate/internal/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {

	r.Use(
		gin.Logger(),
		gin.Recovery(),
	)

	r.POST("/validate", handlers.PostTransactions)

}
