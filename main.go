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

	// store := NewJobStore()
	// if err := store.Add(context.Background(), "job-1", "Send email"); err != nil {
	// 	log.Fatal(err)
	// }

	// using Postgress for using job store comment this and send the store to processor
	repo := &PostgresRepository{
		db: db,
	}

	processor := NewJobProcessor(repo)

	server := &http.Server{
		Addr:              getEnvOrDefault("HTTP_ADDR", ":8080"),
		Handler:           newRouter(processor, db),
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
		getDurationOrDefault("SHUTDOWN_TIMEOUT", 10*time.Second),
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown failed: %v", err)
		return
	}

	log.Println("server stopped gracefully")
}
