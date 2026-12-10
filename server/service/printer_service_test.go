package service

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type rawCall struct {
	printerName string
	columns     int
	fontSize    int
	payload     []byte
}

type textCall struct {
	printerName string
	text        string
}

type documentCall struct {
	printerName  string
	contentType  string
	pageHeightMM float64
	payload      []byte
}

type fakePrinterDevice struct {
	names         []string
	listErr       error
	jobID         string
	rawErr        error
	textErr       error
	documentErr   error
	rawCalls      []rawCall
	textCalls     []textCall
	documentCalls []documentCall
}

func (d *fakePrinterDevice) ListPrinterNames() ([]string, error) {
	return d.names, d.listErr
}

func (d *fakePrinterDevice) SubmitRaw(printerName string, columns, fontSize int, payload []byte) (string, error) {
	d.rawCalls = append(d.rawCalls, rawCall{
		printerName: printerName,
		columns:     columns,
		fontSize:    fontSize,
		payload:     append([]byte(nil), payload...),
	})
	return d.jobID, d.rawErr
}

func (d *fakePrinterDevice) SubmitText(printerName, text string) error {
	d.textCalls = append(d.textCalls, textCall{printerName: printerName, text: text})
	return d.textErr
}

func (d *fakePrinterDevice) SubmitDocument(printerName, contentType string, pageHeightMM float64, payload []byte) (string, error) {
	d.documentCalls = append(d.documentCalls, documentCall{
		printerName:  printerName,
		contentType:  contentType,
		pageHeightMM: pageHeightMM,
		payload:      append([]byte(nil), payload...),
	})
	return d.jobID, d.documentErr
}

func TestPrintUsesThermalTicketForConfiguredManufacturer(t *testing.T) {
	device := &fakePrinterDevice{names: []string{"Epson"}, jobID: "Epson-42"}
	printer := NewPrinterService(device)

	jobID, err := printer.Print(PrintRequest{
		Invoice:      "Café\n\nTotal: R$ 5,00",
		PrinterName:  "Epson",
		Manufacturer: "Epson",
		Columns:      48,
		FontSize:     8,
	})

	require.NoError(t, err)
	assert.Equal(t, "Epson-42", jobID)
	require.Len(t, device.rawCalls, 1)
	call := device.rawCalls[0]
	assert.Equal(t, "Epson", call.printerName)
	assert.Equal(t, 48, call.columns)
	assert.Equal(t, 8, call.fontSize)
	assert.True(t, bytes.HasPrefix(call.payload, []byte{27, 64}))
	assert.Contains(t, string(call.payload), "Cafe")
	assert.Equal(t, byte(10), call.payload[len(call.payload)-1])
	assert.Empty(t, device.textCalls)
}

func TestPrintDocumentUsesSubmitDocument(t *testing.T) {
	device := &fakePrinterDevice{names: []string{"PDF"}, jobID: "PDF-9"}
	printer := NewPrinterService(device)

	jobID, err := printer.Print(PrintRequest{
		Document:     []byte("%PDF-1.4 test"),
		ContentType:  "application/pdf",
		PageHeightMM: 1200.5,
		PrinterName:  "PDF",
		Columns:      48,
		FontSize:     8,
	})

	require.NoError(t, err)
	assert.Equal(t, "PDF-9", jobID)
	require.Len(t, device.documentCalls, 1)
	assert.Equal(t, "PDF", device.documentCalls[0].printerName)
	assert.Equal(t, "application/pdf", device.documentCalls[0].contentType)
	assert.Equal(t, 1200.5, device.documentCalls[0].pageHeightMM)
	assert.Empty(t, device.rawCalls)
	assert.Empty(t, device.textCalls)
}

func TestPrintPDFSendsPlainText(t *testing.T) {
	device := &fakePrinterDevice{}
	printer := NewPrinterService(device)

	jobID, err := printer.Print(PrintRequest{
		Invoice:     "COMANDA",
		PrinterName: "PDF",
		Columns:     48,
		FontSize:    8,
	})

	require.NoError(t, err)
	assert.Empty(t, jobID)
	require.Len(t, device.textCalls, 1)
	assert.Equal(t, textCall{printerName: "PDF", text: "COMANDA\n"}, device.textCalls[0])
	assert.Empty(t, device.rawCalls)
}

func TestPrintRejectsUnknownPrinterAndInvalidSettings(t *testing.T) {
	t.Run("unknown printer", func(t *testing.T) {
		printer := NewPrinterService(&fakePrinterDevice{names: []string{"Epson"}})
		_, err := printer.Print(PrintRequest{Invoice: "COMANDA", PrinterName: "Other", Manufacturer: "Epson", Columns: 48, FontSize: 8})
		require.ErrorIs(t, err, ErrInvalidPrintRequest)
	})

	t.Run("unsupported manufacturer", func(t *testing.T) {
		printer := NewPrinterService(&fakePrinterDevice{})
		_, err := printer.Print(PrintRequest{Invoice: "COMANDA", PrinterName: "Epson", Manufacturer: "Unknown", Columns: 48, FontSize: 8})
		require.ErrorIs(t, err, ErrInvalidPrintRequest)
	})

	t.Run("invalid columns", func(t *testing.T) {
		printer := NewPrinterService(&fakePrinterDevice{})
		_, err := printer.Print(PrintRequest{Invoice: "COMANDA", PrinterName: "Epson", Manufacturer: "Epson", Columns: 256, FontSize: 8})
		require.ErrorIs(t, err, ErrInvalidPrintRequest)
	})

	t.Run("invalid page height", func(t *testing.T) {
		printer := NewPrinterService(&fakePrinterDevice{names: []string{"Epson"}})
		_, err := printer.Print(PrintRequest{
			Document:     []byte("%PDF-1.4"),
			ContentType:  "application/pdf",
			PageHeightMM: 3277,
			PrinterName:  "Epson",
		})
		require.ErrorIs(t, err, ErrInvalidPrintRequest)
	})
}

func TestListPrintersReturnsDeviceError(t *testing.T) {
	printer := NewPrinterService(&fakePrinterDevice{listErr: errors.New("CUPS unavailable")})

	_, err := printer.ListPrinters()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "CUPS unavailable")
}
