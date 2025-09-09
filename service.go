package main

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"
)

// Matcher определяет интерфейс для проверки совпадения строки с шаблоном.
type Matcher interface {
	Match(string) bool
}

// RegexMatcher реализует Matcher для поиска по регулярному выражению.
type RegexMatcher struct {
	re *regexp.Regexp
}

// Match проверяет, соответствует ли строка скомпилированному регулярному выражению.
func (m *RegexMatcher) Match(s string) bool {
	return m.re.MatchString(s)
}

// FixedMatcher реализует Matcher для поиска точного совпадения строки.
type FixedMatcher struct {
	pattern    string
	ignoreCase bool
}

// Match проверяет, содержит ли строка `s` подстроку `pattern`.
func (m *FixedMatcher) Match(s string) bool {
	if m.ignoreCase {
		// Для поиска без учета регистра, обе строки приводятся к нижнему регистру.
		// Шаблон уже был приведен к нижнему регистру при создании FixedMatcher.
		return strings.Contains(strings.ToLower(s), m.pattern)
	}
	return strings.Contains(s, m.pattern)
}

// NewMatcher создает и возвращает подходящий Matcher в зависимости от конфигурации.
func NewMatcher(cfg *Config) (Matcher, error) {
	if cfg.FixedString {
		// Создаем Matcher для точного поиска.
		pattern := cfg.Pattern
		if cfg.IgnoreCase {
			pattern = strings.ToLower(pattern)
		}
		return &FixedMatcher{pattern: pattern, ignoreCase: cfg.IgnoreCase}, nil
	}

	// Создаем Matcher для поиска по регулярному выражению.
	pattern := cfg.Pattern
	if cfg.IgnoreCase {
		// Добавляем флаг `(?i)` для игнорирования регистра.
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("некорректный шаблон регулярного выражения: %w", err)
	}
	return &RegexMatcher{re: re}, nil
}

// findLines - основная функция, которая читает строки, ищет совпадения и выводит результат.
func findLines(cfg *Config, scanner *bufio.Scanner) error {
	matcher, err := NewMatcher(cfg)
	if err != nil {
		return err
	}

	context := NewContext(cfg.ContextBefore)
	count := 0
	lineNum := 0
	contextAfterRemaining := 0 // Счетчик строк, которые нужно напечатать после совпадения.

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		match := matcher.Match(line)
		if cfg.InvertMatch {
			match = !match
		}

		// Добавляем номер строки, если указан флаг -n.
		if cfg.ShowLineNum {
			line = fmt.Sprintf("%d:%s", lineNum, line)
		}

		if match {
			if cfg.ShowCount {
				count++
				continue
			}
			// Если найдено совпадение, печатаем контекст "до" и саму строку.
			context.PrintBefore()
			fmt.Println(line)
			// Устанавливаем счетчик для печати контекста "после".
			contextAfterRemaining = cfg.ContextAfter
		} else if contextAfterRemaining > 0 {
			// Если это строка контекста "после", печатаем ее и уменьшаем счетчик.
			fmt.Println(line)
			contextAfterRemaining--
		} else {
			// Иначе добавляем строку в буфер контекста "до".
			context.Add(line)
		}
	}

	if cfg.ShowCount {
		fmt.Println(count)
	}
	// Возвращаем ошибку, если она возникла во время сканирования.
	return scanner.Err()
}

// Context хранит строки для вывода контекста "до" совпадения.
type Context struct {
	lines []string
	limit int
}

// NewContext создает новый экземпляр Context с заданным лимитом.
func NewContext(limit int) *Context {
	return &Context{
		lines: make([]string, 0, limit),
		limit: limit,
	}
}

// Add добавляет строку в циклический буфер контекста.
func (c *Context) Add(line string) {
	if c.limit == 0 {
		return
	}
	if len(c.lines) == c.limit {
		// Если буфер полон, удаляем самый старый элемент.
		c.lines = c.lines[1:]
	}
	c.lines = append(c.lines, line)
}

// PrintBefore печатает все строки из буфера контекста и очищает его.
func (c *Context) PrintBefore() {
	for _, line := range c.lines {
		fmt.Println(line)
	}
	// Очищаем слайс, сохраняя выделенную память.
	c.lines = c.lines[:0]
}
