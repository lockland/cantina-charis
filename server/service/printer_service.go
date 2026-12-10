package service

import (
	"fmt"
	"math"
	"strings"
)

// PrinterDevice is the local printer. CUPS implements it; tests use a double.
// The print use case depends on this port and does not know lp, lpr, or HTTP.
type PrinterDevice interface {
	ListPrinterNames() ([]string, error)
	SubmitRaw(printerName string, columns, fontSize int, payload []byte) (jobID string, err error)
	SubmitText(printerName, text string) error
	SubmitDocument(printerName, contentType string, pageHeightMM float64, payload []byte) (jobID string, err error)
}

// PrintRequest is the ticket a caller wants to print.
type PrintRequest struct {
	Invoice      string
	Document     []byte
	ContentType  string
	PageHeightMM float64
	PrinterName  string
	Manufacturer string
	Columns      int
	FontSize     int
}

// PrinterService validates a print request, builds the thermal ticket, and sends it through a PrinterDevice.
type PrinterService struct {
	device PrinterDevice
}

// NewPrinterService wires the local printer used by the print routes.
func NewPrinterService(device PrinterDevice) *PrinterService {
	return &PrinterService{device: device}
}

// ListPrinters returns the names installed on the local printer.
func (s *PrinterService) ListPrinters() ([]string, error) {
	return s.device.ListPrinterNames()
}

// Print sends an invoice or a document to the named printer.
func (s *PrinterService) Print(request PrintRequest) (string, error) {
	request, err := request.normalized()
	if err != nil {
		return "", err
	}
	if len(request.Document) > 0 {
		if err := s.requireInstalledPrinter(request.PrinterName); err != nil {
			return "", err
		}
		return s.device.SubmitDocument(request.PrinterName, request.ContentType, request.PageHeightMM, request.Document)
	}
	if request.PrinterName == "PDF" {
		return "", s.device.SubmitText(request.PrinterName, request.Invoice+"\n")
	}

	ticket, err := thermalTicket(request.Invoice, request.Manufacturer)
	if err != nil {
		return "", err
	}
	if err := s.requireInstalledPrinter(request.PrinterName); err != nil {
		return "", err
	}
	return s.device.SubmitRaw(request.PrinterName, request.Columns, request.FontSize, ticket)
}

const maxDocumentBytes = 5 * 1024 * 1024

func (request PrintRequest) normalized() (PrintRequest, error) {
	hasInvoice := strings.TrimSpace(request.Invoice) != ""
	hasDocument := len(request.Document) > 0
	if hasInvoice && hasDocument {
		return PrintRequest{}, invalidPrintRequest("informe invoice ou document, não ambos")
	}
	if !hasInvoice && !hasDocument {
		return PrintRequest{}, invalidPrintRequest("invoice ou document é obrigatório")
	}
	if hasDocument {
		if len(request.Document) > maxDocumentBytes {
			return PrintRequest{}, invalidPrintRequest("documento excede o tamanho máximo permitido")
		}
		if math.IsNaN(request.PageHeightMM) || math.IsInf(request.PageHeightMM, 0) || request.PageHeightMM < 0 || request.PageHeightMM > 3276 {
			return PrintRequest{}, invalidPrintRequest("pageHeightMm deve estar entre 0 e 3276 mm")
		}
		switch request.ContentType {
		case "application/pdf", "image/png":
		default:
			return PrintRequest{}, invalidPrintRequest("contentType deve ser application/pdf ou image/png")
		}
	}
	if strings.TrimSpace(request.PrinterName) == "" {
		return PrintRequest{}, invalidPrintRequest("o campo printer é obrigatório")
	}
	if request.Columns == 0 {
		request.Columns = 48
	}
	if request.FontSize == 0 {
		request.FontSize = 8
	}
	if request.Columns < 1 || request.Columns > 255 {
		return PrintRequest{}, invalidPrintRequest("numberOfColumns deve estar entre 1 e 255")
	}
	if request.FontSize < 1 || request.FontSize > 99 {
		return PrintRequest{}, invalidPrintRequest("fontSize deve estar entre 1 e 99")
	}
	return request, nil
}

func (s *PrinterService) requireInstalledPrinter(printerName string) error {
	names, err := s.device.ListPrinterNames()
	if err != nil {
		return err
	}
	if containsName(names, printerName) {
		return nil
	}
	return invalidPrintRequest("impressora não encontrada: " + printerName)
}

func invalidPrintRequest(reason string) error {
	return fmt.Errorf("%w: %s", ErrInvalidPrintRequest, reason)
}

func containsName(names []string, name string) bool {
	for _, candidate := range names {
		if candidate == name {
			return true
		}
	}
	return false
}
