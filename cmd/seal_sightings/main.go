package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/shashvernl/monitoring_seals/internal/app/sealsightings"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := sealsightings.Run(ctx); err != nil {
		log.Fatal(err)
	}

	log.Println("Сервис наблюдений остановлен")
}
