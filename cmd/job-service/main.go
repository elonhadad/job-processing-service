package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/job-processing-service/internal/config"
	"example.com/job-processing-service/internal/repository/postgres"
	"example.com/job-processing-service/internal/service"
	httptransport "example.com/job-processing-service/internal/transport/http"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {

	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		log.Fatal(err)
	}

	log.Println("PostgreSQL connected")

	// store := memory.New()
	// if err := store.Add(context.Background(), "job-1", "Send email"); err != nil {
	// 	log.Fatal(err)
	// }

	// To use the in-memory store, pass it to the processor instead of repo.
	repo := postgres.New(db)

	processor := service.NewJobProcessor(repo)

	server := &http.Server{
		Addr:              config.EnvOrDefault("HTTP_ADDR", ":8080"),
		Handler:           httptransport.NewRouter(processor, db),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go func() {
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("server error: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	stop()

	log.Println("shutdown requested")

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		config.DurationOrDefault("SHUTDOWN_TIMEOUT", 10*time.Second),
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown failed: %v", err)
		return
	}

	log.Println("server stopped gracefully")
}
