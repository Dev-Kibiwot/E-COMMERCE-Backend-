package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/Dev-Kibiwot/E-COMMERCE-Backend/internal/env"
	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	cfg := config{
		addr: ":3000",
		db:   dbConfig{
			dsn: env.GetString("DB_STRING","user=postgres password=postgres dbname=ecom host=localhost sslmode=disable"),
		},
	}
	
	//logger
	logger := slog.New(slog.NewTextHandler(os.Stdout,nil))
	slog.SetDefault(logger)
	//Database configuration
	conn,err:= pgx.Connect(ctx,cfg.db.dsn)
	if err != nil {
		panic("Unable to connect to database: " + err.Error())
	}
	defer conn.Close(ctx)
	logger.Info("Connected to database successfully")
	api := application{
		config: cfg,
	}
	if err := api.run(api.mount()); err != nil {
		slog.Error("Server failed to start", "error", err)
		// os.exit(1)
	}
}