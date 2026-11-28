package controllers

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakePrinterService struct {
	printers  []string
	jobID     string
	err       error
	lastPrint *recordedPrint
}

type recordedPrint struct {
	invoice      string
	printer      string
	manufacturer string
	columns      int
	fontSize     int
}

func (s fakePrinterService) ListPrinters() ([]string, error) {
	return s.printers, s.err
}

func (s fakePrinterService) Print(invoice, printer, manufacturer string, columns, fontSize int) (string, error) {
	if s.lastPrint != nil {
		*s.lastPrint = recordedPrint{
			invoice:      invoice,
			printer:      printer,
			manufacturer: manufacturer,
			columns:      columns,
			fontSize:     fontSize,
		}
	}
	return s.jobID, s.err
}

func TestPrinterRoutes(t *testing.T) {
	app := fiber.New()
	printed := &recordedPrint{}
	ConfigurePrinterRoutes(app, fakePrinterService{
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
	assert.JSONEq(t, `{"jobId":"Epson-7","message":"Successfully printed","version":"0.0.1"}`, string(body))
	assert.Equal(t, recordedPrint{
		invoice:      "COMANDA — NÃO ENTREGAR",
		printer:      "MPT2-USB",
		manufacturer: "Bematech",
		columns:      32,
		fontSize:     8,
	}, *printed)
}

func TestPrinterRoutesReturnErrors(t *testing.T) {
	app := fiber.New()
	ConfigurePrinterRoutes(app, fakePrinterService{err: errors.New("CUPS unavailable")})

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/printers", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, response.StatusCode)
}
