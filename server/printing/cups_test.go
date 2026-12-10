package printing

import (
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

func TestListPrinterNames(t *testing.T) {
	runner := &fakeRunner{outputs: []string{"printer Epson is idle.  enabled since today\nprinter PDF is idle."}}
	printer := newCupsPrinter(runner)

	names, err := printer.ListPrinterNames()

	require.NoError(t, err)
	assert.Equal(t, []string{"Epson", "PDF"}, names)
	assert.Equal(t, commandCall{name: "lpstat", args: []string{"-p"}}, runner.calls[0])
}

func TestListPrinterNamesParsesPortugueseCUPSOutput(t *testing.T) {
	runner := &fakeRunner{outputs: []string{
		"impressora EPSON_WF_C5790_Series está inativa; habilitada desde hoje\nimpressora MPT2-USB está inativa",
	}}
	printer := newCupsPrinter(runner)

	names, err := printer.ListPrinterNames()

	require.NoError(t, err)
	assert.Equal(t, []string{"EPSON_WF_C5790_Series", "MPT2-USB"}, names)
}

func TestSubmitRawUsesLPAndReturnsJobID(t *testing.T) {
	runner := &fakeRunner{outputs: []string{"request id is Epson-42 (1 file(s))"}}
	printer := newCupsPrinter(runner)
	payload := []byte{27, 64, 'C', 'a', 'f', 'e', 10}

	jobID, err := printer.SubmitRaw("Epson", 48, 8, payload)

	require.NoError(t, err)
	assert.Equal(t, "Epson-42", jobID)
	require.Len(t, runner.calls, 1)
	assert.Equal(t, "lp", runner.calls[0].name)
	assert.Contains(t, runner.calls[0].args, "raw")
	assert.Contains(t, runner.calls[0].args, "media=X48MMY297MM")
	assert.NotContains(t, runner.calls[0].args, "media=Custom.80x210mm")
	assert.Contains(t, runner.calls[0].args, "columns=48")
	assert.Contains(t, runner.calls[0].args, "cpi=8")
	assert.Equal(t, payload, runner.calls[0].stdin)
}

func TestSubmitDocumentUsesLP(t *testing.T) {
	runner := &fakeRunner{outputs: []string{"request id is PDF-9 (1 file(s))"}}
	printer := newCupsPrinter(runner)
	payload := []byte("%PDF-1.4")

	jobID, err := printer.SubmitDocument("MPT2-USB", "application/pdf", 0, payload)

	require.NoError(t, err)
	assert.Equal(t, "PDF-9", jobID)
	require.Len(t, runner.calls, 1)
	assert.Equal(t, "lp", runner.calls[0].name)
	assert.Contains(t, runner.calls[0].args, "document-format=application/pdf")
	assert.Contains(t, runner.calls[0].args, "media=X48MMY297MM")
	assert.Contains(t, runner.calls[0].args, "print-scaling=fit")
	assert.NotContains(t, runner.calls[0].args, "print-scaling=fill")
	assert.NotContains(t, runner.calls[0].args, "fit-to-page")
	assert.NotContains(t, runner.calls[0].args, "raw")
	assert.Equal(t, payload, runner.calls[0].stdin)
}

func TestSubmitDocumentSkipsScalingForPDFQueue(t *testing.T) {
	runner := &fakeRunner{outputs: []string{"request id is PDF-1 (1 file(s))"}}
	printer := newCupsPrinter(runner)

	_, err := printer.SubmitDocument("PDF", "application/pdf", 77, []byte("%PDF"))

	require.NoError(t, err)
	assert.NotContains(t, runner.calls[0].args, "print-scaling=fill")
}

func TestSubmitDocumentUsesCustomMediaHeight(t *testing.T) {
	runner := &fakeRunner{outputs: []string{"request id is MPT2-USB-11 (1 file(s))"}}
	printer := newCupsPrinter(runner)

	_, err := printer.SubmitDocument("MPT2-USB", "application/pdf", 1200.5, []byte("%PDF"))

	require.NoError(t, err)
	assert.Contains(t, runner.calls[0].args, "media=Custom.58x1201mm")
	assert.Contains(t, runner.calls[0].args, "print-scaling=fit")
}

func TestSubmitDocumentRejectsMediaHeightAboveDriverLimit(t *testing.T) {
	runner := &fakeRunner{}
	printer := newCupsPrinter(runner)

	_, err := printer.SubmitDocument("MPT2-USB", "application/pdf", 3276.1, []byte("%PDF"))

	require.ErrorContains(t, err, "limite de 3276 mm")
	assert.Empty(t, runner.calls)
}

func TestSubmitTextUsesLPR(t *testing.T) {
	runner := &fakeRunner{}
	printer := newCupsPrinter(runner)

	err := printer.SubmitText("PDF", "COMANDA\n")

	require.NoError(t, err)
	require.Len(t, runner.calls, 1)
	assert.Equal(t, "lpr", runner.calls[0].name)
	assert.Equal(t, []string{"-P", "PDF"}, runner.calls[0].args)
	assert.Equal(t, []byte("COMANDA\n"), runner.calls[0].stdin)
}

func TestListPrinterNamesReturnsCUPSError(t *testing.T) {
	printer := newCupsPrinter(&fakeRunner{errors: []error{errors.New("CUPS unavailable")}})

	_, err := printer.ListPrinterNames()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "CUPS unavailable")
}
