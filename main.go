package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// Repuesto modela los datos de control de almacén automotriz
type Repuesto struct {
	ID          int     `json:"id"`
	SKU         string  `json:"sku"`
	Descripcion string  `json:"descripcion"`
	Stock       int     `json:"stock"`
	Precio      float64 `json:"precio"`
}

// Slice global precargado en memoria
var inventarioRepuestos = []Repuesto{
	{
		ID:          1,
		SKU:         "REP-001",
		Descripcion: "Filtro de aceite sintético",
		Stock:       45,
		Precio:      12.50,
	},
	{
		ID:          2,
		SKU:         "REP-002",
		Descripcion: "Juego de pastillas de freno delanteras",
		Stock:       20,
		Precio:      38.00,
	},
	{
		ID:          3,
		SKU:         "REP-003",
		Descripcion: "Bujía de iridio estándar",
		Stock:       100,
		Precio:      8.75,
	},
	{
		ID:          4,
		SKU:         "REP-004",
		Descripcion: "Amortiguador delantero a gas",
		Stock:       12,
		Precio:      65.00,
	},
}

// obtenerRecursos maneja las peticiones GET en /recursos
func obtenerRecursos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido. Use GET.", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(inventarioRepuestos); err != nil {
		http.Error(w, "Error al serializar los datos a JSON", http.StatusInternalServerError)
	}
}

func main() {
	http.HandleFunc("/recursos", obtenerRecursos)

	fmt.Println("Servidor HTTP iniciado en http://localhost:8080")
	fmt.Println("Endpoint disponible: http://localhost:8080/recursos")

	log.Fatal(http.ListenAndServe(":8080", nil))
}