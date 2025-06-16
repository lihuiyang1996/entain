package application

import (
	"context"
	"entain/api/route"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type App struct {
	Env *Env
	DB  *gorm.DB
}

func NewApp() *App {
	env := LoadEnv()
	db := InitDB(env)

	app := App{
		Env: env,
		DB:  db,
	}
	return &app
}

func (a *App) Run() error {
	// Init Route
	webGin := gin.Default()
	route.Setup(a.DB, webGin)

	// Listen for OS interrupt signals for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	server := &http.Server{
		Addr:    a.Env.ServerAddress,
		Handler: webGin, // Gin HTTP handler
	}

	go func() {
		log.Println("Starting server...")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")

	ctxShutdown, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(ctxShutdown); err != nil {
		fmt.Println("Failed to shutdown HTTP server:", err)
	}

	CloseDB(a.DB)

	log.Println("Shutdown complete.")
	return nil
}
