package service

import (
	"fmt"
	"strings"
)

// PrinterDevice is the local printer. CUPS implements it; tests use a double.
// The print use case depends on this port and does not know lp, lpr, or HTTP.
type PrinterDevice interface {
	ListPrinterNames() ([]string, error)
	SubmitRaw(printerName string, columns, fontSize int, payload []byte) (jobID string, err error)
	SubmitText(printerName, text string) error
}

// PrintRequest is the ticket a caller wants to print.
type PrintRequest struct {
	Invoice      string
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

// Print sends the invoice to the named printer. The printer "PDF" receives plain text; the others receive a thermal ticket.
func (s *PrinterService) Print(request PrintRequest) (string, error) {
	request, err := request.normalized()
	if err != nil {
		return "", err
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

func (request PrintRequest) normalized() (PrintRequest, error) {
	if strings.TrimSpace(request.Invoice) == "" {
		return PrintRequest{}, invalidPrintRequest("o campo invoice é obrigatório")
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
