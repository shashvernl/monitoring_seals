package main

import (
	"context"
	"net/http"
	"os"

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

			w.Write([]byte(swaggerPage))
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
        href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui.css"
    >
</head>

<body>
    <div id="swagger-ui"></div>

    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>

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
