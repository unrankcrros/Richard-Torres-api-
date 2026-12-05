package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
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

var siguienteID = 5

func responderJSON(w http.ResponseWriter, codigo int, datos interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	if err := json.NewEncoder(w).Encode(datos); err != nil {
		log.Println("Error al codificar respuesta JSON:", err)
	}
}

func buscarIndicePorID(id int) int {
	for i, item := range inventarioRepuestos {
		if item.ID == id {
			return i
		}
	}
	return -1
}

// manejarRecursos gestiona GET y POST en /recursos
func manejarRecursos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		responderJSON(w, http.StatusOK, inventarioRepuestos)

	case http.MethodPost:
		var nuevo Repuesto
		err := json.NewDecoder(r.Body).Decode(&nuevo)
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{
				"error": "JSON mal formado en la petición",
			})
			return
		}

		nuevo.ID = siguienteID
		siguienteID++
		inventarioRepuestos = append(inventarioRepuestos, nuevo)

		responderJSON(w, http.StatusCreated, nuevo)

	default:
		responderJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Método no permitido. Use GET o POST.",
		})
	}
}

// manejarRecursoPorID gestiona GET, PUT y DELETE en /recursos/{id}
func manejarRecursoPorID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/recursos/")
	if idStr == "" || strings.Contains(idStr, "/") {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Debe indicar un ID válido en la ruta",
		})
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "El ID debe ser un número entero positivo",
		})
		return
	}

	indice := buscarIndicePorID(id)
	if indice == -1 {
		responderJSON(w, http.StatusNotFound, map[string]string{
			"error": "Repuesto no encontrado",
		})
		return
	}

	switch r.Method {
	case http.MethodGet:
		responderJSON(w, http.StatusOK, inventarioRepuestos[indice])

	case http.MethodPut:
		var actualizado Repuesto
		err := json.NewDecoder(r.Body).Decode(&actualizado)
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{
				"error": "JSON mal formado en la petición",
			})
			return
		}

		actualizado.ID = id
		inventarioRepuestos[indice] = actualizado

		responderJSON(w, http.StatusOK, actualizado)

	case http.MethodDelete:
		inventarioRepuestos = append(inventarioRepuestos[:indice], inventarioRepuestos[indice+1:]...)
		responderJSON(w, http.StatusOK, map[string]string{
			"mensaje": "Repuesto eliminado correctamente",
		})

	default:
		responderJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Método no permitido. Use GET, PUT o DELETE.",
		})
	}
}

func main() {
	http.HandleFunc("/recursos", manejarRecursos)
	http.HandleFunc("/recursos/", manejarRecursoPorID)

	fmt.Println("Servidor HTTP iniciado en http://localhost:8080")
	fmt.Println("Endpoints disponibles:")
	fmt.Println("  GET / POST        -> http://localhost:8080/recursos")
	fmt.Println("  GET / PUT / DELETE -> http://localhost:8080/recursos/{id}")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
