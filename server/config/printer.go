package config

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/lockland/cantina-charis/server/controllers"
)

// ConfigurePrinter liga o servidor local de impressão.
// As origens são o gestor de pedidos do iFood e a aplicação local, que chamam este processo direto.
func ConfigurePrinter(app *fiber.App, printer controllers.PrinterService) {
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
	controllers.RegisterPrinterRoutes(app, printer)
}
