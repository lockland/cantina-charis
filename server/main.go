package main

import (
	"flag"
	"log"
	"net"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/config"
	"github.com/lockland/cantina-charis/server/database"
	"github.com/lockland/cantina-charis/server/printing"
)

func main() {
	dbPath := flag.String("db", "./cantina.db", "caminho do arquivo do banco SQLite")
	serverPort := flag.String("port", "8080", "porta do servidor HTTP")
	startPrinterServer := flag.Bool("printer", false, "inicia o servidor de impressão em 127.0.0.1")
	flag.Parse()

	database.Connect(*dbPath)

	app := fiber.New(config.FiberConfig())
	config.Configure(app)

	if *startPrinterServer {
		startPrinterServerGoroutine()
	}

	port := os.Getenv("API_PORT")
	if port == "" {
		port = *serverPort
	}

	log.Fatal(app.Listen(":" + port))
}

func startPrinterServerGoroutine() {
	printerPort := os.Getenv("PRINTER_PORT")
	if printerPort == "" {
		printerPort = "4013"
	}
	printerApp := fiber.New(config.FiberConfig())
	config.ConfigurePrinter(printerApp, printing.NewService())
	printerListener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", printerPort))
	if err != nil {
		log.Fatalf("não foi possível iniciar o servidor de impressão em 127.0.0.1:%s: %v", printerPort, err)
	}
	go func() {
		if err := printerApp.Listener(printerListener); err != nil {
			log.Printf("servidor de impressão encerrado: %v", err)
		}
	}()
}
