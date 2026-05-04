package utils

import (
	"LlamaTrader/logic"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
)

func ReadFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer func(file *os.File) {
		err := file.Close()
		ErrorCheck(err, "Failed to close file: "+filename)
	}(file) // Ensure the file is closed after reading

	var result []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		result = append(result, scanner.Text()) // Read line and add to slice
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func ErrorCheck(err error, message string) {
	if err != nil {
		if message != "" {
			panic(message + ": " + err.Error())
		}
		panic(err)
	}
}

func ErrorCheckCont(err error, message string) {
	if err != nil {
		if message != "" {
			fmt.Println(colorRed + message + ": " + err.Error())
		}
		fmt.Println(colorRed + err.Error() + colorReset)
	}
}

func FmtInfo(title string, info string) string {
	return fmt.Sprintf(colorWhite + title + ": " + colorGreen + info + colorReset)
}

func FmtTitle(title string) string {
	return fmt.Sprintf(colorPurple+title+colorReset) + "\n"
}

func FmtBars() string {
	return fmt.Sprintf(colorPurple+"=================="+colorReset) + "\n"
}

func FmtError(err string) string {
	return fmt.Sprintf(colorRed + "Error: " + err + colorReset)
}

func FmtWarning(warning string) string {
	return fmt.Sprintf(colorYellow + "Warning: " + warning + colorReset)
}

func SaveMarketData(symbol string, bars []logic.BarData) error {
	// Ensure assets directory exists
	if err := os.MkdirAll("assets", 0755); err != nil {
		return fmt.Errorf("failed to create assets directory: %w", err)
	}

	file, err := os.Create(fmt.Sprintf("assets/%s.txt", symbol))
	if err != nil {
		return fmt.Errorf("failed to create file for %s: %w", symbol, err)
	}
	defer func(file *os.File) {
		err := file.Close()
		ErrorCheck(err, "Failed to close file: "+symbol)
	}(file)

	writer := bufio.NewWriter(file)
	for _, bar := range bars {
		// Format: timestamp,open,high,low,close,volume
		line := fmt.Sprintf("%d,%.4f,%.4f,%.4f,%.4f,%d\n",
			bar.Timestamp.Unix(),
			bar.Open,
			bar.High,
			bar.Low,
			bar.Close,
			bar.Volume)
		if _, err := writer.WriteString(line); err != nil {
			return fmt.Errorf("failed to write data for %s: %w", symbol, err)
		}
	}
	return writer.Flush()
}

func LoadMarketData(symbol string) ([]logic.BarData, error) {
	filename := fmt.Sprintf("assets/%s.txt", symbol)
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file for %s: %w", symbol, err)
	}
	defer file.Close()

	var bars []logic.BarData
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var bar logic.BarData
		parts := strings.Split(scanner.Text(), ",")
		if len(parts) != 6 {
			continue
		}

		timestamp, _ := strconv.ParseInt(parts[0], 10, 64)
		bar.Timestamp = time.Unix(timestamp, 0)
		bar.Open, _ = strconv.ParseFloat(parts[1], 64)
		bar.High, _ = strconv.ParseFloat(parts[2], 64)
		bar.Low, _ = strconv.ParseFloat(parts[3], 64)
		bar.Close, _ = strconv.ParseFloat(parts[4], 64)
		bar.Volume, _ = strconv.ParseInt(parts[5], 10, 64)

		bars = append(bars, bar)
	}
	return bars, nil
}
