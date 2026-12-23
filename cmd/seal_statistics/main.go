package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/shashvernl/monitoring_seals/internal/app/sealstatistics"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := sealstatistics.Run(ctx); err != nil {
		log.Fatal(err)
	}

	log.Println("Сервис статистики остановлен")
}
