package main

import (
	"aidoc-backend/internal/pkg/config"
	"fmt"
)

func main() {
	cfg := config.MustLoad("")
	fmt.Println("env=", cfg.App.Env)
	fmt.Println("tokenTTL=", cfg.Auth.TokenTTL)
	fmt.Println("refreshTTL=", cfg.Auth.RefreshTTL)
}
