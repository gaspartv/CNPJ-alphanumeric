package router

import (
	"github.com/gaspartv/CNPJ-alphanumeric/src/config"
	"github.com/gaspartv/CNPJ-alphanumeric/src/internal/handler"
	"github.com/gin-gonic/gin"
)

func InitializeRoutes(env *config.Env) {
	router := gin.Default()

	cnpjHandler := handler.NewCNPJHandler(env)
	cnpjRoutes := router.Group("cnpj")
	{
		cnpjRoutes.GET("validate", cnpjHandler.Validate)
		cnpjRoutes.GET("generate", cnpjHandler.Generate)
	}

	router.Run(":" + env.Port)
}
