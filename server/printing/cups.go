package printing

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// CupsPrinter talks to printers installed in CUPS. It does not validate the ticket or choose a manufacturer.
type CupsPrinter struct {
	runner commandRunner
}

// NewCupsPrinter runs lpstat, lp, and lpr on the local machine.
func NewCupsPrinter() *CupsPrinter {
	return &CupsPrinter{runner: execCommandRunner{}}
}

func newCupsPrinter(runner commandRunner) *CupsPrinter {
	return &CupsPrinter{runner: runner}
}

type commandRunner interface {
	Run(name string, args []string, stdin []byte) ([]byte, error)
}

type execCommandRunner struct{}

func (execCommandRunner) Run(name string, args []string, stdin []byte) ([]byte, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cmd.Stdin = bytes.NewReader(stdin)
	return cmd.CombinedOutput()
}

// ListPrinterNames returns the queue names reported by lpstat.
func (p *CupsPrinter) ListPrinterNames() ([]string, error) {
	output, err := p.runner.Run("lpstat", []string{"-p"}, nil)
	if err != nil {
		return nil, fmt.Errorf("consultar impressoras CUPS: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return printerNames(output), nil
}

// SubmitDocument sends a PDF or image with lp as a normal print job (not raw ESC/POS).
func (p *CupsPrinter) SubmitDocument(printerName, contentType string, pageHeightMM float64, payload []byte) (string, error) {
	args := []string{"-d", printerName}
	if strings.TrimSpace(contentType) != "" {
		args = append(args, "-o", "document-format="+contentType)
	}
	scalingOptions, err := documentScalingOptions(printerName, pageHeightMM)
	if err != nil {
		return "", err
	}
	args = append(args, scalingOptions...)
	args = append(args, "-")
	output, err := p.runner.Run("lp", args, payload)
	if err != nil {
		return "", fmt.Errorf("imprimir documento: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return jobIDFromLPOutput(output), nil
}

// SubmitText sends a plain-text document with lpr. The print use case uses this for the printer named PDF.
func (p *CupsPrinter) SubmitText(printerName, text string) error {
	output, err := p.runner.Run("lpr", []string{"-P", printerName}, []byte(text))
	if err != nil {
		return fmt.Errorf("imprimir documento PDF: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

// SubmitRaw sends an already encoded ticket with lp in raw mode.
func (p *CupsPrinter) SubmitRaw(printerName string, columns, fontSize int, payload []byte) (string, error) {
	args := []string{
		"-d", printerName,
		"-o", "raw",
		"-o", "media=X48MMY297MM",
		"-o", "columns=" + strconv.Itoa(columns),
		"-o", "cpi=" + strconv.Itoa(fontSize),
		"-o", "lpi=6",
		"-o", "number-up=1",
		"-",
	}
	output, err := p.runner.Run("lp", args, payload)
	if err != nil {
		return "", fmt.Errorf("enviar impressão para CUPS: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return jobIDFromLPOutput(output), nil
}

func documentScalingOptions(printerName string, pageHeightMM float64) ([]string, error) {
	if printerName == "PDF" {
		return nil, nil
	}
	if math.IsNaN(pageHeightMM) || math.IsInf(pageHeightMM, 0) || pageHeightMM < 0 {
		return nil, fmt.Errorf("altura de página inválida")
	}
	media := "X48MMY297MM"
	if pageHeightMM > 0 {
		pageHeightMM = math.Ceil(pageHeightMM)
		if pageHeightMM < 20 {
			pageHeightMM = 20
		}
		if pageHeightMM > 3276 {
			return nil, fmt.Errorf("altura do documento excede o limite de 3276 mm da impressora")
		}
		media = fmt.Sprintf("Custom.58x%.0fmm", pageHeightMM)
	}
	return []string{
		"-o", "media=" + media,
		"-o", "print-scaling=fit",
	}, nil
}

func printerNames(output []byte) []string {
	names := make([]string, 0)
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && (fields[0] == "printer" || fields[0] == "impressora") {
			names = append(names, fields[1])
		}
	}
	return names
}

func jobIDFromLPOutput(output []byte) string {
	fields := strings.Fields(string(output))
	if len(fields) >= 4 && fields[0] == "request" && fields[1] == "id" && fields[2] == "is" {
		return fields[3]
	}
	return ""
}
