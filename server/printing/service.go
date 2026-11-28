package printing

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const Version = "0.0.1"

var ErrInvalidRequest = errors.New("invalid print request")

type printerCommands struct {
	cut  []byte
	init []byte
	feed byte
}

var supportedPrinters = map[string]printerCommands{
	"Bematech": {cut: []byte{27, 109}, init: []byte{27, 64}, feed: 10},
	"Brother":  {cut: []byte{27, 105, 77}, init: []byte{27, 64}, feed: 12},
	"Daruma":   {cut: []byte{27, 109}, init: []byte{27, 64}, feed: 10},
	"Diebold":  {cut: []byte{27, 109}, init: []byte{27, 64}, feed: 10},
	"Elgin":    {cut: []byte{29, 86, 65, 0}, init: []byte{27, 64}, feed: 10},
	"Epson":    {cut: []byte{29, 86, 65, 0}, init: []byte{27, 64}, feed: 10},
	"Gainscha": {cut: []byte{29, 86, 65, 0}, init: []byte{27, 64}, feed: 10},
	"Sweda":    {cut: []byte{29, 86, 1}, init: []byte{27, 109}, feed: 10},
	"Tanca":    {cut: []byte{27, 109}, init: []byte{27, 109}, feed: 10},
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

type Service struct {
	runner commandRunner
}

func NewService() *Service {
	return &Service{runner: execCommandRunner{}}
}

func newService(runner commandRunner) *Service {
	return &Service{runner: runner}
}

func (s *Service) ListPrinters() ([]string, error) {
	output, err := s.runner.Run("lpstat", []string{"-p"}, nil)
	if err != nil {
		return nil, fmt.Errorf("consultar impressoras CUPS: %w: %s", err, strings.TrimSpace(string(output)))
	}

	printers := make([]string, 0)
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && (fields[0] == "printer" || fields[0] == "impressora") {
			printers = append(printers, fields[1])
		}
	}
	return printers, nil
}

func (s *Service) Print(invoice, printerName, manufacturer string, columns, fontSize int) (string, error) {
	if strings.TrimSpace(invoice) == "" {
		return "", fmt.Errorf("%w: o campo invoice é obrigatório", ErrInvalidRequest)
	}
	if strings.TrimSpace(printerName) == "" {
		return "", fmt.Errorf("%w: o campo printer é obrigatório", ErrInvalidRequest)
	}
	if columns == 0 {
		columns = 48
	}
	if fontSize == 0 {
		fontSize = 8
	}
	if columns < 1 || columns > 255 {
		return "", fmt.Errorf("%w: numberOfColumns deve estar entre 1 e 255", ErrInvalidRequest)
	}
	if fontSize < 1 || fontSize > 99 {
		return "", fmt.Errorf("%w: fontSize deve estar entre 1 e 99", ErrInvalidRequest)
	}

	if printerName == "PDF" {
		output, err := s.runner.Run("lpr", []string{"-P", printerName}, []byte(invoice+"\n"))
		if err != nil {
			return "", fmt.Errorf("imprimir documento PDF: %w: %s", err, strings.TrimSpace(string(output)))
		}
		return "", nil
	}

	commands, ok := supportedPrinters[manufacturer]
	if !ok {
		return "", fmt.Errorf("%w: fabricante de impressora não suportado: %s", ErrInvalidRequest, manufacturer)
	}
	printers, err := s.ListPrinters()
	if err != nil {
		return "", err
	}
	if !contains(printers, printerName) {
		return "", fmt.Errorf("%w: impressora não encontrada: %s", ErrInvalidRequest, printerName)
	}

	data := printerBuffer(invoice, commands)
	args := []string{
		"-d", printerName,
		"-o", "raw",
		"-o", "media=Custom.80x210mm",
		"-o", "columns=" + strconv.Itoa(columns),
		"-o", "cpi=" + strconv.Itoa(fontSize),
		"-o", "lpi=6",
		"-o", "number-up=1",
		"-",
	}
	output, err := s.runner.Run("lp", args, data)
	if err != nil {
		return "", fmt.Errorf("enviar impressão para CUPS: %w: %s", err, strings.TrimSpace(string(output)))
	}
	fields := strings.Fields(string(output))
	if len(fields) >= 4 && fields[0] == "request" && fields[1] == "id" && fields[2] == "is" {
		return fields[3], nil
	}
	return "", nil
}

func printerBuffer(invoice string, commands printerCommands) []byte {
	var buffer bytes.Buffer
	buffer.Write(commands.init)
	for _, line := range strings.Split(invoice, "\n") {
		if strings.TrimSpace(line) == "" {
			buffer.WriteByte(commands.feed)
			continue
		}
		buffer.WriteString(asciiText(line))
		buffer.WriteByte(commands.feed)
	}
	buffer.Write(bytes.Repeat([]byte{commands.feed}, 3))
	buffer.Write(commands.cut)
	buffer.Write([]byte{10, 10, 10, 10})
	return buffer.Bytes()
}

func asciiText(value string) string {
	decomposed := norm.NFD.String(value)
	var result strings.Builder
	for _, r := range decomposed {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		switch r {
		case '\u00a0':
			r = ' '
		case '×':
			r = 'x'
		case '–', '—':
			r = '-'
		case 'º':
			r = 'o'
		}
		if r > unicode.MaxASCII {
			continue
		}
		result.WriteRune(r)
	}
	return result.String()
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
