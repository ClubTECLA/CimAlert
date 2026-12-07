package main

import (
	"context"
	"log/slog"
	"time"
)

func ejecutarLimpiezaArchivosPendientes(
	ctx context.Context,
	limpiar func(context.Context) error,
	intervalo time.Duration,
) {
	ticker := time.NewTicker(intervalo)
	defer ticker.Stop()

	ejecutar := func() {
		intentoCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		if err := limpiar(intentoCtx); err != nil {
			slog.ErrorContext(
				ctx,
				"error al reintentar borrados de multimedia pendientes",
				"error", err,
			)
		}
	}

	// Primer intento al arrancar la API.
	ejecutar()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ejecutar()
		}
	}
}
