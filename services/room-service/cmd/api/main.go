package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	roomhttp "github.com/Sam44556/hotel-management/services/room-service/internal/adapters/inbound/http"
	"github.com/Sam44556/hotel-management/services/room-service/internal/adapters/inbound/http/handler"
	"github.com/Sam44556/hotel-management/services/room-service/internal/adapters/outbound/postgres"
	"github.com/Sam44556/hotel-management/services/room-service/internal/application/usecase"
	"github.com/Sam44556/hotel-management/services/room-service/internal/infrastructure/config"
	"github.com/Sam44556/hotel-management/services/room-service/internal/infrastructure/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	startupCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	pool, err := database.NewPostgresPool(
		startupCtx,
		cfg.DatabaseURL,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	// 1. Create the PostgreSQL adapter.
	roomRepository := postgres.NewRoomRepository(pool)

	// 2. Inject the repository into the application use case.
	roomUseCase := usecase.NewRoomUseCase(roomRepository)

	// 3. Inject the use case into the HTTP handler.
	roomHandler := handler.NewRoomHandler(roomUseCase)

	// 4. Register HTTP routes.
	router := roomhttp.NewRouter(roomHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start the HTTP server.
	go func() {
		log.Printf("Room Service running on port %s", port)

		if err := server.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Gracefully shut down when the process receives a signal.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	log.Println("Room Service stopped")
}
