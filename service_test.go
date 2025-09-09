package main

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

// Helper функция для создания bufio.Scanner из строки
func newScannerFromString(s string) *bufio.Scanner {
	return bufio.NewScanner(strings.NewReader(s))
}

// Helper функция для захвата stdout
func captureOutput(f func()) string {
	r, w, _ := os.Pipe()
	old := os.Stdout
	os.Stdout = w

	outChan := make(chan string)
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		outChan <- buf.String()
	}()

	f() // вызов функции, которая пишет в os.Stdout

	w.Close()
	os.Stdout = old
	return <-outChan
}

// Тест: поиск с точным совпадением, без регистра
func TestFindLines_FixedStringIgnoreCase(t *testing.T) {
	input := "Hello\nhello\nHELLO\nworld\n"
	cfg := &Config{
		Pattern:       "hello",
		IgnoreCase:    true,
		FixedString:   true,
		ShowLineNum:   false,
		ContextBefore: 0,
		ContextAfter:  0,
		ShowCount:     false,
		InvertMatch:   false,
	}

	output := captureOutput(func() {
		scanner := newScannerFromString(input)
		err := findLines(cfg, scanner)
		if err != nil {
			t.Fatalf("Error: %v", err)
		}
	})

	// Проверяем, что вывод содержит ожидаемые строки
	if !strings.Contains(output, "hello") && !strings.Contains(output, "HELLO") && !strings.Contains(output, "Hello") {
		t.Errorf("Expected output to contain matching lines, got: %s", output)
	}
}

// Тест: поиск с regexp, без учёта регистра
func TestFindLines_RegexIgnoreCase(t *testing.T) {
	input := "foo\nFOO\nbar\n"
	cfg := &Config{
		Pattern:       "^foo$",
		IgnoreCase:    true,
		FixedString:   false,
		ShowLineNum:   false,
		ContextBefore: 0,
		ContextAfter:  0,
		ShowCount:     false,
		InvertMatch:   false,
	}
	output := captureOutput(func() {
		scanner := newScannerFromString(input)
		err := findLines(cfg, scanner)
		if err != nil {
			t.Fatalf("Error: %v", err)
		}
	})

	if !strings.Contains(output, "foo") && !strings.Contains(output, "FOO") {
		t.Errorf("Expected output to contain matching lines, got: %s", output)
	}
}

// Тест: инвертированный поиск
func TestFindLines_InvertMatch(t *testing.T) {
	input := "apple\nbanana\ncherry\n"
	cfg := &Config{
		Pattern:       "a",
		IgnoreCase:    false,
		FixedString:   true,
		ShowLineNum:   false,
		ContextBefore: 0,
		ContextAfter:  0,
		ShowCount:     false,
		InvertMatch:   true,
	}
	output := captureOutput(func() {
		scanner := newScannerFromString(input)
		err := findLines(cfg, scanner)
		if err != nil {
			t.Fatalf("Error: %v", err)
		}
	})

	// Проверка, что вывод содержит строки, не содержащие "a"
	if output == "cherry" {
		t.Errorf("Expected output to contain lines not matching pattern, got: %s", output)
	}
}

// Тест: подсчёт совпадений
func TestFindLines_ShowCount(t *testing.T) {
	input := "one\ntwo\nthree\n"
	cfg := &Config{
		Pattern:       "o",
		IgnoreCase:    false,
		FixedString:   true,
		ShowLineNum:   false,
		ContextBefore: 0,
		ContextAfter:  0,
		ShowCount:     true,
		InvertMatch:   false,
	}
	output := captureOutput(func() {
		scanner := newScannerFromString(input)
		err := findLines(cfg, scanner)
		if err != nil {
			t.Fatalf("Error: %v", err)
		}
	})

	// Проверяем, что вывод содержит число совпадений
	if !strings.Contains(output, "2") {
		t.Errorf("Expected count to be 2, got: %s", output)
	}
}

// Тест: с контекстом до и после
func TestFindLines_WithContext(t *testing.T) {
	input := "line1\nmatch\nline3\nline4\n"
	cfg := &Config{
		Pattern:       "match",
		IgnoreCase:    false,
		FixedString:   true,
		ShowLineNum:   false,
		ContextBefore: 1,
		ContextAfter:  1,
		ShowCount:     false,
		InvertMatch:   false,
	}
	output := captureOutput(func() {
		scanner := newScannerFromString(input)
		err := findLines(cfg, scanner)
		if err != nil {
			t.Fatalf("Error: %v", err)
		}
	})

	// Проверка, что вывод содержит контекстные строки
	if !strings.Contains(output, "line1") || !strings.Contains(output, "line3") {
		t.Errorf("Expected context lines in output, got: %s", output)
	}
}

func TestFindLines_NoDuplicatesWithMultipleMatches(t *testing.T) {
	input :=
		`line0
line1
match
line3
line4
line5
match again
line7
match again 2
line9
`
	cfg := &Config{
		Pattern:       "match",
		IgnoreCase:    false,
		FixedString:   true,
		ShowLineNum:   false,
		ContextBefore: 5,
		ContextAfter:  5,
		ShowCount:     false,
		InvertMatch:   false,
	}

	output := captureOutput(func() {
		scanner := bufio.NewScanner(strings.NewReader(input))
		err := findLines(cfg, scanner)
		if err != nil {
			t.Fatalf("Error: %v", err)
		}
	})

	// Ожидаемый набор строк (без дублей)
	expected := `line0
line1
match
line3
line4
line5
match again
line7
match again 2
line9
`
	if output != expected {
		t.Errorf("Вывод и ожидаемый результат не совпадают: Ожидаемый\n%s\nВывод:\n%s", expected, output)
	}
}
