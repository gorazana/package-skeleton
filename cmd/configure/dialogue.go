package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
)

var (
	errCancelled   = errors.New("Cancelled; no files were changed.")
	errInterrupted = errors.New("Interrupted; no files were changed.")
)

type dialogue struct {
	ctx    context.Context
	input  *bufio.Reader
	output io.Writer
	colors bool
}

func (d dialogue) ask(label, suggestion string) (string, error) {
	if d.ctx.Err() != nil {
		return "", errInterrupted
	}
	display := suggestion
	if strings.IndexFunc(display, unicode.IsControl) >= 0 {
		display = strconv.Quote(display)
	}
	prompt := emphasize(label, "1", d.colors)
	if display != "" {
		prompt += " [" + display + "]"
	}
	if _, err := fmt.Fprint(d.output, prompt+": "); err != nil {
		return "", fmt.Errorf("write prompt: %w", err)
	}
	line, err := d.readLine()
	if strings.ContainsRune(line, '\x03') || errors.Is(err, context.Canceled) {
		return "", errInterrupted
	}
	if err != nil {
		if errors.Is(err, io.EOF) {
			return "", errors.New("end of input; cancelled without changing files")
		}
		return "", fmt.Errorf("read answer: %w", err)
	}
	answer := strings.TrimSpace(line)
	if answer == ":cancel" {
		return "", errCancelled
	}
	if answer == "" {
		return suggestion, nil
	}
	return answer, nil
}

func (d dialogue) readLine() (string, error) {
	// The signal-aware command must be able to stop even while a terminal read
	// is blocked. Injected readers using context.Background need no goroutine.
	if d.ctx.Done() == nil {
		return d.input.ReadString('\n')
	}
	type line struct {
		value string
		err   error
	}
	read := make(chan line, 1)
	go func() {
		value, err := d.input.ReadString('\n')
		read <- line{value, err}
	}()
	select {
	case <-d.ctx.Done():
		return "", context.Canceled
	case result := <-read:
		if d.ctx.Err() != nil {
			return "", context.Canceled
		}
		return result.value, result.err
	}
}

func interactiveColors(input io.Reader, output io.Writer) bool {
	if _, disabled := os.LookupEnv("NO_COLOR"); disabled || os.Getenv("TERM") == "dumb" {
		return false
	}
	return characterDevice(input) && characterDevice(output)
}

func characterDevice(value any) bool {
	file, ok := value.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func emphasize(value, color string, enabled bool) string {
	if !enabled {
		return value
	}
	return "\x1b[" + color + "m" + value + "\x1b[0m"
}
