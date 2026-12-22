package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"

	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_sightings_api"
)

const specPath = "internal/pb/swagger/seal_sightings_api/seal_sightings.swagger.json"

func newRouter(
	ctx context.Context,
	handler pb.SealSightingsServiceServer,
) (http.Handler, error) {
	spec, err := os.ReadFile(specPath)
	if err != nil {
		return nil, err
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(spec, &document); err != nil || document["paths"] == nil {
		return nil, fmt.Errorf("некорректная спецификация Swagger: %s", specPath)
	}
	document["info"] = json.RawMessage(`{
		"title":"SealBase — мониторинг тюленей",
		"version":"1.0.0",
		"description":"Выберите вид и регион из справочников. Даты передавайте в формате RFC 3339, например 2026-01-15T12:00:00Z. После изменения наблюдения статистика обновляется асинхронно."
	}`)
	spec, err = json.Marshal(document)
	if err != nil {
		return nil, err
	}

	gateway := runtime.NewServeMux()

	err = pb.RegisterSealSightingsServiceHandlerServer(
		ctx,
		gateway,
		handler,
	)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()

	mux.Handle("/api/", gateway)
	assets := "https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14"
	if dir := os.Getenv("SWAGGER_UI_DIR"); dir != "" {
		assets = "/swagger/assets"
		for _, name := range []string{"swagger-ui.css", "swagger-ui-bundle.js"} {
			path := filepath.Join(dir, name)
			if _, err := os.Stat(path); err != nil {
				return nil, err
			}
			mux.HandleFunc("GET "+assets+"/"+name, func(w http.ResponseWriter, r *http.Request) {
				http.ServeFile(w, r, path)
			})
		}
	}
	page := strings.ReplaceAll(swaggerPage, "{{assets}}", assets)

	mux.HandleFunc(
		"GET /swagger/openapi.json",
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			w.Write(spec)
		},
	)

	mux.HandleFunc(
		"GET /swagger/{$}",
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(
				"Content-Type",
				"text/html; charset=utf-8",
			)

			w.Write([]byte(page))
		},
	)

	return mux, nil
}

const swaggerPage = `<!doctype html>
<html lang="ru">
<head>
    <meta charset="utf-8">
    <title>SealBase | Мониторинг тюленей</title>

    <link
        rel="stylesheet"
        href="{{assets}}/swagger-ui.css"
    >
</head>

<body>
    <div id="swagger-ui"></div>

    <script src="{{assets}}/swagger-ui-bundle.js"></script>

    <script>
        SwaggerUIBundle({
            url: "/swagger/openapi.json",
            dom_id: "#swagger-ui",
            validatorUrl: null,
            defaultModelsExpandDepth: -1
        })
    </script>
</body>
</html>`
