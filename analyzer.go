package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

type LogLevel string

const (
	DEBUG LogLevel = "DEBUG"
	INFO  LogLevel = "INFO"
	WARN  LogLevel = "WARN"
	ERROR LogLevel = "ERROR"
	FATAL LogLevel = "FATAL"
)

type LogEntry struct {
	Timestamp time.Time
	Level     LogLevel
	Message   string
	RawLine   string
}

type LogStats struct {
	TotalLines    int
	LevelCounts   map[LogLevel]int
	ErrorPatterns map[string]int
	TimeRange     struct {
		Start time.Time
		End   time.Time
	}
	TopErrors []ErrorCount
}

type ErrorCount struct {
	Pattern string
	Count   int
}

type LogAnalyzer struct {
	FilePath    string
	FilterLevel LogLevel
	ShowStats   bool
	ShowErrors  bool
	Limit       int
	Pattern     string
}

var logPatterns = []*regexp.Regexp{
	// Common log formats
	regexp.MustCompile(`(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2})\s+\[?(\w+)\]?\s+(.+)`),
	regexp.MustCompile(`(\d{2}/\d{2}/\d{4}\s+\d{2}:\d{2}:\d{2})\s+(\w+)\s+(.+)`),
	regexp.MustCompile(`\[(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})\]\s+(\w+):\s+(.+)`),
}

var timeFormats = []string{
	"2006-01-02 15:04:05",
	"02/01/2006 15:04:05",
	"2006-01-02T15:04:05",
}

func (la *LogAnalyzer) parseLogLine(line string) *LogEntry {
	for _, pattern := range logPatterns {
		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 4 {
			entry := &LogEntry{RawLine: line}
			
			// Parse timestamp
			for _, format := range timeFormats {
				if t, err := time.Parse(format, matches[1]); err == nil {
					entry.Timestamp = t
					break
				}
			}
			
			// Parse level
			levelStr := strings.ToUpper(matches[2])
			switch levelStr {
			case "DEBUG", "DBG":
				entry.Level = DEBUG
			case "INFO", "INF":
				entry.Level = INFO
			case "WARN", "WARNING", "WRN":
				entry.Level = WARN
			case "ERROR", "ERR":
				entry.Level = ERROR
			case "FATAL", "FTL":
				entry.Level = FATAL
			default:
				entry.Level = INFO
			}
			
			entry.Message = matches[3]
			return entry
		}
	}
	
	// If no pattern matches, treat as INFO level
	return &LogEntry{
		Level:   INFO,
		Message: line,
		RawLine: line,
	}
}

func (la *LogAnalyzer) analyzeFile() (*LogStats, []LogEntry, error) {
	file, err := os.Open(la.FilePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	stats := &LogStats{
		LevelCounts:   make(map[LogLevel]int),
		ErrorPatterns: make(map[string]int),
	}
	
	var entries []LogEntry
	scanner := bufio.NewScanner(file)
	
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		
		stats.TotalLines++
		entry := la.parseLogLine(line)
		
		// Update stats
		stats.LevelCounts[entry.Level]++
		
		// Track time range
		if !entry.Timestamp.IsZero() {
			if stats.TimeRange.Start.IsZero() || entry.Timestamp.Before(stats.TimeRange.Start) {
				stats.TimeRange.Start = entry.Timestamp
			}
			if stats.TimeRange.End.IsZero() || entry.Timestamp.After(stats.TimeRange.End) {
				stats.TimeRange.End = entry.Timestamp
			}
		}
		
		// Collect error patterns
		if entry.Level == ERROR || entry.Level == FATAL {
			pattern := la.extractErrorPattern(entry.Message)
			stats.ErrorPatterns[pattern]++
		}
		
		// Filter by level if specified
		if la.FilterLevel != "" && entry.Level != la.FilterLevel {
			continue
		}
		
		// Filter by pattern if specified
		if la.Pattern != "" && !strings.Contains(strings.ToLower(entry.Message), strings.ToLower(la.Pattern)) {
			continue
		}
		
		entries = append(entries, *entry)
		
		// Apply limit
		if la.Limit > 0 && len(entries) >= la.Limit {
			break
		}
	}
	
	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("error reading file: %v", err)
	}
	
	// Sort error patterns by count
	stats.TopErrors = la.sortErrorPatterns(stats.ErrorPatterns)
	
	return stats, entries, nil
}

func (la *LogAnalyzer) extractErrorPattern(message string) string {
	// Remove specific details to find common patterns
	patterns := []struct {
		regex *regexp.Regexp
		replacement string
	}{
		{regexp.MustCompile(`\d+`), "N"},
		{regexp.MustCompile(`"[^"]*"`), `"STRING"`},
		{regexp.MustCompile(`'[^']*'`), `'STRING'`},
		{regexp.MustCompile(`\b\w+@\w+\.\w+\b`), "EMAIL"},
		{regexp.MustCompile(`\b\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}\b`), "IP"},
		{regexp.MustCompile(`\b[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}\b`), "UUID"},
	}
	
	result := message
	for _, p := range patterns {
		result = p.regex.ReplaceAllString(result, p.replacement)
	}
	
	// Truncate if too long
	if len(result) > 100 {
		result = result[:100] + "..."
	}
	
	return result
}

func (la *LogAnalyzer) sortErrorPatterns(patterns map[string]int) []ErrorCount {
	var sorted []ErrorCount
	for pattern, count := range patterns {
		sorted = append(sorted, ErrorCount{Pattern: pattern, Count: count})
	}
	
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Count > sorted[j].Count
	})
	
	// Return top 10
	if len(sorted) > 10 {
		sorted = sorted[:10]
	}
	
	return sorted
}

func (la *LogAnalyzer) printStats(stats *LogStats) {
	fmt.Println("=== LOG ANALYSIS STATISTICS ===")
	fmt.Printf("Total Lines: %d\n", stats.TotalLines)
	fmt.Println()
	
	fmt.Println("Log Levels:")
	levels := []LogLevel{DEBUG, INFO, WARN, ERROR, FATAL}
	for _, level := range levels {
		if count, exists := stats.LevelCounts[level]; exists && count > 0 {
			percentage := float64(count) / float64(stats.TotalLines) * 100
			fmt.Printf("  %-6s: %6d (%.1f%%)\n", level, count, percentage)
		}
	}
	fmt.Println()
	
	if !stats.TimeRange.Start.IsZero() && !stats.TimeRange.End.IsZero() {
		fmt.Printf("Time Range: %s to %s\n", 
			stats.TimeRange.Start.Format("2006-01-02 15:04:05"),
			stats.TimeRange.End.Format("2006-01-02 15:04:05"))
		duration := stats.TimeRange.End.Sub(stats.TimeRange.Start)
		fmt.Printf("Duration: %s\n", duration.String())
		fmt.Println()
	}
}

func (la *LogAnalyzer) printErrors(stats *LogStats) {
	if len(stats.TopErrors) == 0 {
		fmt.Println("No error patterns found.")
		return
	}
	
	fmt.Println("=== TOP ERROR PATTERNS ===")
	for i, err := range stats.TopErrors {
		fmt.Printf("%2d. [%d times] %s\n", i+1, err.Count, err.Pattern)
	}
	fmt.Println()
}

func (la *LogAnalyzer) printEntries(entries []LogEntry) {
	fmt.Println("=== LOG ENTRIES ===")
	for _, entry := range entries {
		timestamp := ""
		if !entry.Timestamp.IsZero() {
			timestamp = entry.Timestamp.Format("2006-01-02 15:04:05") + " "
		}
		fmt.Printf("%s[%s] %s\n", timestamp, entry.Level, entry.Message)
	}
}