package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/service"
)

// printerAPIVersion is the version the local printer client reads on every response.
const printerAPIVersion = "0.0.1"

type printerUseCase interface {
	ListPrinters() ([]string, error)
	Print(request service.PrintRequest) (string, error)
}

type PrinterController struct {
	printer printerUseCase
}

func NewPrinterController(printer printerUseCase) *PrinterController {
	return &PrinterController{printer: printer}
}

// RegisterPrinterRoutes exposes the local printer API. Middleware stays in config.ConfigurePrinter.
func RegisterPrinterRoutes(app fiber.Router, printer printerUseCase) {
	controller := NewPrinterController(printer)
	app.Get("/", controller.Index)
	app.Get("/printers", controller.GetPrinters)
	app.Post("/print", controller.Print)
}

func (c *PrinterController) Index(ctx fiber.Ctx) error {
	return ctx.JSON(fiber.Map{"message": "ok", "version": printerAPIVersion})
}

func (c *PrinterController) GetPrinters(ctx fiber.Ctx) error {
	printers, err := c.printer.ListPrinters()
	if err != nil {
		slog.Error("failed to list CUPS printers", "remote_addr", ctx.IP(), "error", err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"message": "Não foi possível obter a lista de impressoras.",
			"detail":  err.Error(),
			"version": printerAPIVersion,
		})
	}
	return ctx.JSON(fiber.Map{"printers": printers, "version": printerAPIVersion})
}

type printRequest struct {
	Invoice       string `json:"invoice"`
	PrinterConfig struct {
		Printer             string     `json:"printer"`
		PrinterManufacturer string     `json:"printerManufacturer"`
		NumberOfColumns     requestInt `json:"numberOfColumns"`
		FontSize            requestInt `json:"fontSize"`
	} `json:"printerConfig"`
}

func (request printRequest) toPrintRequest() service.PrintRequest {
	return service.PrintRequest{
		Invoice:      request.Invoice,
		PrinterName:  request.PrinterConfig.Printer,
		Manufacturer: request.PrinterConfig.PrinterManufacturer,
		Columns:      int(request.PrinterConfig.NumberOfColumns),
		FontSize:     int(request.PrinterConfig.FontSize),
	}
}

type requestInt int

func (value *requestInt) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "null" {
		return fmt.Errorf("must be an integer or a quoted integer")
	}

	var number int
	if err := json.Unmarshal(data, &number); err == nil {
		*value = requestInt(number)
		return nil
	}

	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return fmt.Errorf("must be an integer or a quoted integer")
	}
	number, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		return fmt.Errorf("must be an integer or a quoted integer: %w", err)
	}
	*value = requestInt(number)
	return nil
}

func (c *PrinterController) Print(ctx fiber.Ctx) error {
	var request printRequest
	if err := ctx.Bind().JSON(&request); err != nil {
		slog.Warn("printer request rejected",
			"remote_addr", ctx.IP(),
			"reason", "invalid_json",
			"error", err,
		)
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"message": "JSON inválido.",
			"detail":  err.Error(),
			"version": printerAPIVersion,
		})
	}
	if request.Invoice == "" || request.PrinterConfig.Printer == "" {
		slog.Warn("printer request rejected",
			"remote_addr", ctx.IP(),
			"reason", "missing_required_fields",
		)
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"message": "invoice e printerConfig.printer são obrigatórios.",
			"version": printerAPIVersion,
		})
	}

	jobID, err := c.printer.Print(request.toPrintRequest())
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrInvalidPrintRequest) {
			status = http.StatusBadRequest
		}
		slog.Error("printer job failed",
			"remote_addr", ctx.IP(),
			"printer", request.PrinterConfig.Printer,
			"manufacturer", request.PrinterConfig.PrinterManufacturer,
			"status", status,
			"error", err,
		)
		return ctx.Status(status).JSON(fiber.Map{
			"message": "Não foi possível imprimir o documento.",
			"detail":  err.Error(),
			"version": printerAPIVersion,
		})
	}

	slog.Info("printer job submitted",
		"remote_addr", ctx.IP(),
		"printer", request.PrinterConfig.Printer,
		"manufacturer", request.PrinterConfig.PrinterManufacturer,
		"job_id", jobID,
	)
	response := fiber.Map{"message": "Successfully printed", "version": printerAPIVersion}
	if jobID != "" {
		response["jobId"] = jobID
	}
	return ctx.JSON(response)
}
