package config

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/lockland/cantina-charis/server/controllers"
	"github.com/lockland/cantina-charis/server/printing"
	"github.com/lockland/cantina-charis/server/service"
)

// ConfigurePrinter wires the local printer HTTP server.
// The origins are the iFood order manager and the local app, which call this process directly.
func ConfigurePrinter(app *fiber.App) {
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"https://gestordepedidos.ifood.com.br",
			"https://gestordepedidos-homologation.ifood.com.br",
			"http://localhost:4200",
			"http://localhost:8080",
			"http://localhost:5173",
			"http://127.0.0.1:8080",
			"http://127.0.0.1:5173",
		},
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
		AllowHeaders: []string{"Content-Type"},
	}))
	printer := service.NewPrinterService(printing.NewCupsPrinter())
	controllers.RegisterPrinterRoutes(app, printer)
}
