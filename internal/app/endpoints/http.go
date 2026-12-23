package endpoints

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

// Router exposes only the generated API and its OpenAPI document.
func Router(gateway http.Handler, path, title string) (http.Handler, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var spec map[string]json.RawMessage
	if json.Unmarshal(data, &spec) != nil || spec["paths"] == nil {
		return nil, fmt.Errorf("некорректная спецификация Swagger: %s", path)
	}
	spec["info"], _ = json.Marshal(map[string]string{"title": "SealBase — " + title, "version": "1.0.0", "description": "Даты укажите в формате RFC 3339. После изменения наблюдений кэш статистики обновляется асинхронно."})
	data, err = json.Marshal(spec)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", gateway)
	mux.HandleFunc("GET /swagger.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(data)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		origin := r.Header.Get("Origin")
		if origin == "http://127.0.0.1:8080" || origin == "http://localhost:8080" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		mux.ServeHTTP(w, r)
	}), nil
}
