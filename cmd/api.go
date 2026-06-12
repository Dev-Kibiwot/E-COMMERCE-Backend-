package main

import (
	"log"
	"net/http"
	"time"
	"github.com/Dev-Kibiwot/E-COMMERCE-Backend/internal/products"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)

// mount
func (app * application) mount() http.Handler {
	r := chi.NewRouter()
	//middlewares
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("root."))
	})
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("All good"))
	})
	productService := products.NewService()
	productHandler := products.NewHandler(productService)
	r.Get("/products", productHandler.ListProducts)
	return r;
}
//run
func (app *application) run(h http.Handler) error{
	srv := http.Server{
		Addr: app.config.addr,
		Handler: h,
		WriteTimeout: 10 * time.Second,
		ReadTimeout: 10 * time.Second,
		IdleTimeout: 60 * time.Second,
	}
	log.Printf("Server has started at address %s", app.config.addr)
	return srv.ListenAndServe()
}

type application struct {
	config config
}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}