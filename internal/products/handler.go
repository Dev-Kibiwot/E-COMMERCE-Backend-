package products

import (
	"log"
	"net/http"
	"github.com/Dev-Kibiwot/E-COMMERCE-Backend/internal/products/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	//1. Call the sevice -> ListProduct
	err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Printf("Failed to list products, error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	//2. Return the response in json
	products := struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	}{
		ID: 1, Name: "Chicken",
	}
	json.Write(w, http.StatusOK, products)
}