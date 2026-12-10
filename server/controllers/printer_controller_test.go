package controllers

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakePrinterUseCase struct {
	printers  []string
	jobID     string
	err       error
	lastPrint *service.PrintRequest
}

func (s fakePrinterUseCase) ListPrinters() ([]string, error) {
	return s.printers, s.err
}

func (s fakePrinterUseCase) Print(request service.PrintRequest) (string, error) {
	if s.lastPrint != nil {
		*s.lastPrint = request
	}
	return s.jobID, s.err
}

func TestPrinterRoutes(t *testing.T) {
	app := fiber.New()
	printed := &service.PrintRequest{}
	RegisterPrinterRoutes(app, fakePrinterUseCase{
		printers:  []string{"Epson"},
		jobID:     "Epson-7",
		lastPrint: printed,
	})

	indexResponse, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, indexResponse.StatusCode)

	printerResponse, err := app.Test(httptest.NewRequest(http.MethodGet, "/printers", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, printerResponse.StatusCode)

	request := httptest.NewRequest(http.MethodPost, "/print", strings.NewReader(
		`{"invoice":"COMANDA — NÃO ENTREGAR","printerConfig":{"printer":"MPT2-USB","printerManufacturer":"Bematech","numberOfColumns":"32","fontSize":8}}`,
	))
	request.Header.Set("Content-Type", "application/json")
	printResponse, err := app.Test(request)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, printResponse.StatusCode)
	assert.Contains(t, printResponse.Header.Get("Content-Type"), "application/json")
	body, err := io.ReadAll(printResponse.Body)
	require.NoError(t, err)
	assert.JSONEq(t, `{"jobId":"Epson-7","message":"Successfully printed","version":"0.0.2"}`, string(body))
	assert.Equal(t, service.PrintRequest{
		Invoice:      "COMANDA — NÃO ENTREGAR",
		PrinterName:  "MPT2-USB",
		Manufacturer: "Bematech",
		Columns:      32,
		FontSize:     8,
	}, *printed)
}

func TestPrinterRoutesPrintDocument(t *testing.T) {
	app := fiber.New()
	printed := &service.PrintRequest{}
	RegisterPrinterRoutes(app, fakePrinterUseCase{
		printers:  []string{"PDF"},
		jobID:     "PDF-3",
		lastPrint: printed,
	})

	request := httptest.NewRequest(http.MethodPost, "/print", strings.NewReader(
		`{"document":{"contentType":"application/pdf","base64":"JVBERi0xLjQK","pageHeightMm":1200.5},"printerConfig":{"printer":"PDF","printerManufacturer":"Epson","numberOfColumns":48,"fontSize":8}}`,
	))
	request.Header.Set("Content-Type", "application/json")
	printResponse, err := app.Test(request)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, printResponse.StatusCode)
	require.NotNil(t, printed)
	assert.Equal(t, "PDF", printed.PrinterName)
	assert.Equal(t, "application/pdf", printed.ContentType)
	assert.Equal(t, 1200.5, printed.PageHeightMM)
	assert.Equal(t, []byte("%PDF-1.4\n"), printed.Document)
}

func TestPrinterRoutesReturnErrors(t *testing.T) {
	t.Run("printer failure", func(t *testing.T) {
		app := fiber.New()
		RegisterPrinterRoutes(app, fakePrinterUseCase{err: errors.New("CUPS unavailable")})

		response, err := app.Test(httptest.NewRequest(http.MethodGet, "/printers", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, response.StatusCode)
	})

	t.Run("invalid print request", func(t *testing.T) {
		app := fiber.New()
		RegisterPrinterRoutes(app, fakePrinterUseCase{err: service.ErrInvalidPrintRequest})

		request := httptest.NewRequest(http.MethodPost, "/print", strings.NewReader(
			`{"invoice":"COMANDA","printerConfig":{"printer":"Epson","printerManufacturer":"Unknown"}}`,
		))
		request.Header.Set("Content-Type", "application/json")
		response, err := app.Test(request)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, response.StatusCode)
	})
}
