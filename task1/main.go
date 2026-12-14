package main

import (
	"errors"
	"fmt"
	"math"
)

const (
	_        = iota
	KB int64 = 1 << (10 * iota)
	MB
	GB
	TB
)

const (
	SecondsPerMinute = 60
	SecondsPerHour   = 60 * SecondsPerMinute
)

func HumanSize(bytes int64) string {
	if bytes < 0 {
		return "invalid"
	}

	switch {
	case bytes >= TB:
		return fmt.Sprintf("%.2f TB", float64(bytes)/float64(TB))
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func FormatDuration(seconds int) string {
	if seconds < 0 {
		return "invalid"
	}

	hours := seconds / SecondsPerHour
	minutes := (seconds % SecondsPerHour) / SecondsPerMinute
	secs:= seconds % SecondsPerMinute

	switch {
	case hours > 0:
		return fmt.Sprintf("%dh %02dm %02ds", hours, minutes, secs)
	case minutes > 0:
		return fmt.Sprintf("%dm %02ds", minutes, secs)
	default:
		return fmt.Sprintf("%ds", secs)
	}
}

func ReadingTime(pages int, pagesPerHour float64) (string, error) {
	if pagesPerHour <= 0 {
		return "", errors.New("pages per hour must be positive")
	}
	if pages < 0 {
			return "", errors.New("pages must not be negative")
	}

	totalSeconds := math.Round(float64(pages) / pagesPerHour * float64(SecondsPerHour))
	return FormatDuration(int(totalSeconds)), nil
}

func main() {
	fmt.Printf("%s | %s | %s | %s\n", HumanSize(0), HumanSize(512), HumanSize(1536), HumanSize(5*MB))
	fmt.Printf("%s | %s | %s\n", HumanSize(3*GB), HumanSize(TB), HumanSize(-1))

	fmt.Printf("%s | %s | %s | %s\n", FormatDuration(7509), FormatDuration(309), FormatDuration(9), FormatDuration(-5))


	t, err := ReadingTime(352, 40)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Printf("%d pages at %.0f pages/hour: %s\n", 352, 40.0, t)
	}

	t, err = ReadingTime(120, 45)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Printf("%d pages at %.0f pages/hour: %s\n", 120, 45.0, t)
	}

	t, err = ReadingTime(100, 0)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println(t)
	}
}
