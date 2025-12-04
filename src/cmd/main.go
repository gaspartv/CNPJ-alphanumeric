package main

import (
	"github.com/gaspartv/CNPJ-alphanumeric/src/config"
	"github.com/gaspartv/CNPJ-alphanumeric/src/internal/router"
)

func main() {
	env, err := config.ValidateEnv()
	if err != nil {
		panic(err)
	}

	router.InitializeRoutes(env)
}
