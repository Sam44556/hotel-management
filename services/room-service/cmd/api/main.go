package main

import (
	"context"
	"log"
	"time"

	"github.com/Sam44556/hotel-management/services/room-service/internal/adapters/outbound/postgres"
	"github.com/Sam44556/hotel-management/services/room-service/internal/infrastructure/config"
	"github.com/Sam44556/hotel-management/services/room-service/internal/infrastructure/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	roomRepository := postgres.NewRoomRepository(pool)

	_ = roomRepository

	log.Println("Room Service database connection established successfully")
}
