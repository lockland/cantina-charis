package service

import (
	"bytes"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// printerCommands are the ESC/POS sequences for one thermal manufacturer.
// The bytes stay here because they describe the ticket, not the CUPS transport.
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

func thermalTicket(invoice, manufacturer string) ([]byte, error) {
	commands, ok := supportedPrinters[manufacturer]
	if !ok {
		return nil, invalidPrintRequest("fabricante de impressora não suportado: " + manufacturer)
	}
	return printerBuffer(invoice, commands), nil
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

// asciiText drops accents. These thermal printers print a single-byte code page and would drop or replace Unicode.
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
