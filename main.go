package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
)

// Config хранит конфигурацию утилиты, полученную из флагов командной строки.
type Config struct {
	Pattern       string // Шаблон для поиска
	IgnoreCase    bool   // Игнорировать регистр
	InvertMatch   bool   // Инвертировать поиск (выводить несовпадающие строки)
	FixedString   bool   // Искать точное совпадение, а не регулярное выражение
	ShowLineNum   bool   // Показывать номера строк
	ContextBefore int    // Количество строк контекста до совпадения
	ContextAfter  int    // Количество строк контекста после совпадения
	ShowCount     bool   // Показывать количество совпадений
}

// main - точка входа в программу.
// Она вызывает основную логику в функции run и обрабатывает ошибки.
func main() {
	if err := run(); err != nil {
		// В случае ошибки выводим ее в stderr и завершаем программу с ненулевым кодом.
		_, _ = fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run инкапсулирует основную логику приложения.
func run() error {
	// Парсим флаги командной строки.
	cfg, args, err := parseFlags()
	if err != nil {
		return err
	}

	// Получаем шаблон для поиска из аргументов.
	pattern, err := getPattern(args)
	if err != nil {
		return err
	}
	cfg.Pattern = pattern

	// Получаем источник для чтения данных (файл или stdin).
	reader, closeFile, err := getReader(args)
	if err != nil {
		return err
	}
	// Если был открыт файл, гарантируем его закрытие при выходе из функции.
	if closeFile != nil {
		defer func() {
			if closeErr := closeFile(); closeErr != nil {
				if err == nil { // Если основной ошибки не было, возвращаем ошибку закрытия файла.
					err = closeErr
				} else { // Если была основная ошибка, логируем ошибку закрытия файла.
					_, _ = fmt.Fprintln(os.Stderr, "error closing file:", closeErr)
				}
			}
		}()
	}

	// Создаем сканер для чтения данных и запускаем основную функцию поиска.
	scanner := bufio.NewScanner(reader)
	err = findLines(cfg, scanner)
	return err
}

// parseFlags разбирает флаги командной строки и возвращает структуру Config.
func parseFlags() (*Config, []string, error) {
	cfg := &Config{}
	var beforeAndAfter int

	// Определяем флаги.
	flag.IntVar(&cfg.ContextAfter, "A", 0, "Количество строк после совпадения")
	flag.IntVar(&cfg.ContextBefore, "B", 0, "Количество строк до совпадения")
	flag.IntVar(&beforeAndAfter, "C", 0, "Количество строк до/после совпадения")
	flag.BoolVar(&cfg.ShowCount, "c", false, "Подсчёт совпадений")
	flag.BoolVar(&cfg.IgnoreCase, "i", false, "Игнорировать регистр")
	flag.BoolVar(&cfg.InvertMatch, "v", false, "Обратить фильтр (выводить несовпадающие строки)")
	flag.BoolVar(&cfg.FixedString, "F", false, "Использовать фиксированное совпадение")
	flag.BoolVar(&cfg.ShowLineNum, "n", false, "Выводить номер строки перед каждой строкой")

	// Выполняем парсинг.
	flag.Parse()

	// Флаг -C устанавливает контекст до и после.
	if beforeAndAfter > 0 {
		cfg.ContextBefore = beforeAndAfter
		cfg.ContextAfter = beforeAndAfter
	}

	// Возвращаем конфигурацию и оставшиеся аргументы (шаблон и имя файла).
	return cfg, flag.Args(), nil
}

// getPattern извлекает шаблон поиска из аргументов командной строки.
func getPattern(args []string) (string, error) {
	if len(args) < 1 {
		return "", fmt.Errorf("не указан шаблон для поиска")
	}
	return args[0], nil
}

// getReader определяет источник данных: файл или стандартный ввод (stdin).
// Возвращает io.Reader для чтения и функцию для закрытия файла (если он был открыт).
func getReader(args []string) (io.Reader, func() error, error) {
	// Если имя файла не указано (меньше 2 аргументов), читаем из stdin.
	if len(args) < 2 {
		return os.Stdin, nil, nil
	}

	// Иначе открываем файл, указанный вторым аргументом.
	fileName := args[1]
	file, err := os.Open(fileName)
	if err != nil {
		return nil, nil, fmt.Errorf("не удалось открыть файл %s: %w", fileName, err)
	}

	// Возвращаем файл как io.Reader и его метод Close для последующего вызова.
	return file, file.Close, nil
}
