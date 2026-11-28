package printing

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type commandCall struct {
	name  string
	args  []string
	stdin []byte
}

type fakeRunner struct {
	outputs []string
	errors  []error
	calls   []commandCall
}

func (r *fakeRunner) Run(name string, args []string, stdin []byte) ([]byte, error) {
	r.calls = append(r.calls, commandCall{name: name, args: args, stdin: append([]byte(nil), stdin...)})
	index := len(r.calls) - 1
	var output []byte
	if index < len(r.outputs) {
		output = []byte(r.outputs[index])
	}
	if index < len(r.errors) && r.errors[index] != nil {
		return output, r.errors[index]
	}
	return output, nil
}

func TestListPrinters(t *testing.T) {
	runner := &fakeRunner{outputs: []string{"printer Epson is idle.  enabled since today\nprinter PDF is idle."}}
	service := newService(runner)

	printers, err := service.ListPrinters()

	require.NoError(t, err)
	assert.Equal(t, []string{"Epson", "PDF"}, printers)
	assert.Equal(t, commandCall{name: "lpstat", args: []string{"-p"}}, runner.calls[0])
}

func TestListPrintersParsesPortugueseCUPSOutput(t *testing.T) {
	runner := &fakeRunner{outputs: []string{
		"impressora EPSON_WF_C5790_Series está inativa; habilitada desde hoje\nimpressora MPT2-USB está inativa",
	}}
	service := newService(runner)

	printers, err := service.ListPrinters()

	require.NoError(t, err)
	assert.Equal(t, []string{"EPSON_WF_C5790_Series", "MPT2-USB"}, printers)
}

func TestPrintUsesRawCUPSJobForConfiguredManufacturer(t *testing.T) {
	runner := &fakeRunner{outputs: []string{
		"printer Epson is idle.",
		"request id is Epson-42 (1 file(s))",
	}}
	service := newService(runner)

	jobID, err := service.Print("Café\n\nTotal: R$ 5,00", "Epson", "Epson", 48, 8)

	require.NoError(t, err)
	assert.Equal(t, "Epson-42", jobID)
	require.Len(t, runner.calls, 2)
	assert.Equal(t, "lp", runner.calls[1].name)
	assert.Contains(t, runner.calls[1].args, "raw")
	assert.Contains(t, runner.calls[1].args, "columns=48")
	assert.Contains(t, runner.calls[1].args, "cpi=8")
	assert.True(t, bytes.HasPrefix(runner.calls[1].stdin, []byte{27, 64}))
	assert.Contains(t, string(runner.calls[1].stdin), "Cafe")
	assert.Equal(t, byte(10), runner.calls[1].stdin[len(runner.calls[1].stdin)-1])
}

func TestPrintPDFUsesLPRWithoutManufacturer(t *testing.T) {
	runner := &fakeRunner{}
	service := newService(runner)

	jobID, err := service.Print("COMANDA", "PDF", "", 48, 8)

	require.NoError(t, err)
	assert.Empty(t, jobID)
	require.Len(t, runner.calls, 1)
	assert.Equal(t, "lpr", runner.calls[0].name)
	assert.Equal(t, []string{"-P", "PDF"}, runner.calls[0].args)
	assert.Equal(t, []byte("COMANDA\n"), runner.calls[0].stdin)
}

func TestPrintRejectsUnknownPrinterAndInvalidSettings(t *testing.T) {
	t.Run("unknown printer", func(t *testing.T) {
		service := newService(&fakeRunner{outputs: []string{"printer Epson is idle."}})
		_, err := service.Print("COMANDA", "Other", "Epson", 48, 8)
		require.ErrorIs(t, err, ErrInvalidRequest)
	})

	t.Run("unsupported manufacturer", func(t *testing.T) {
		service := newService(&fakeRunner{})
		_, err := service.Print("COMANDA", "Epson", "Unknown", 48, 8)
		require.ErrorIs(t, err, ErrInvalidRequest)
	})

	t.Run("invalid columns", func(t *testing.T) {
		service := newService(&fakeRunner{})
		_, err := service.Print("COMANDA", "Epson", "Epson", 256, 8)
		require.ErrorIs(t, err, ErrInvalidRequest)
	})
}

func TestListPrintersReturnsCUPSError(t *testing.T) {
	service := newService(&fakeRunner{errors: []error{errors.New("CUPS unavailable")}})

	_, err := service.ListPrinters()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "CUPS unavailable")
}
