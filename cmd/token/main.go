package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Aotorun/ticketflow/internal/auth"
	"github.com/Aotorun/ticketflow/internal/config"
	"github.com/google/uuid"
)

func main() {
	cfg := config.Load()
	userID, err := uuid.Parse(os.Args[1])
	if err != nil {
		log.Fatalf("parse user id: %v", err)
	}

	token, err := auth.Issue([]byte(cfg.JWTSecret), userID, time.Hour)
	if err != nil {
		log.Fatalf("issue token: %v", err)
	}

	fmt.Println(token)
}
