package pkg

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

var items = make(map[string]string)

func ItemsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(items)
	case http.MethodPost:
		key := r.URL.Query().Get("id")
		value := r.URL.Query().Get("value")
		items[key] = value
		fmt.Fprintf(w, "Item added: %s=%s", key, value)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func ItemHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/item/")

	switch r.Method {
	case http.MethodPut:
		value := r.URL.Query().Get("value")
		items[id] = value
		fmt.Fprintf(w, "Item updated: %s=%s", id, value)
	case http.MethodDelete:
		delete(items, id)
		fmt.Fprintf(w, "Item deleted: %s", id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
