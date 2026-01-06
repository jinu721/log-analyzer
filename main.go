package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	var (
		filePath    = flag.String("file", "", "Path to log file (required)")
		filterLevel = flag.String("level", "", "Filter by log level (DEBUG, INFO, WARN, ERROR, FATAL)")
		showStats   = flag.Bool("stats", true, "Show statistics summary")
		showErrors  = flag.Bool("errors", false, "Show top error patterns")
		showEntries = flag.Bool("entries", false, "Show filtered log entries")
		limit       = flag.Int("limit", 0, "Limit number of entries to show (0 = no limit)")
		pattern     = flag.String("pattern", "", "Filter entries containing this text")
		help        = flag.Bool("help", false, "Show help message")
	)

	flag.Usage = showUsage
	flag.Parse()

	if *help {
		showUsage()
		return
	}

	if *filePath == "" {
		fmt.Println("Error: -file parameter is required")
		fmt.Println("Use -help for usage information")
		os.Exit(1)
	}

	// Validate file exists
	if _, err := os.Stat(*filePath); os.IsNotExist(err) {
		fmt.Printf("Error: File '%s' does not exist\n", *filePath)
		os.Exit(1)
	}

	// Validate log level
	var filterLogLevel LogLevel
	if *filterLevel != "" {
		levelUpper := strings.ToUpper(*filterLevel)
		switch levelUpper {
		case "DEBUG", "DBG":
			filterLogLevel = DEBUG
		case "INFO", "INF":
			filterLogLevel = INFO
		case "WARN", "WARNING", "WRN":
			filterLogLevel = WARN
		case "ERROR", "ERR":
			filterLogLevel = ERROR
		case "FATAL", "FTL":
			filterLogLevel = FATAL
		default:
			fmt.Printf("Error: Invalid log level '%s'\n", *filterLevel)
			fmt.Println("Valid levels: DEBUG, INFO, WARN, ERROR, FATAL")
			os.Exit(1)
		}
	}

	// Create analyzer
	analyzer := &LogAnalyzer{
		FilePath:    *filePath,
		FilterLevel: filterLogLevel,
		ShowStats:   *showStats,
		ShowErrors:  *showErrors,
		Limit:       *limit,
		Pattern:     *pattern,
	}

	// Analyze the file
	fmt.Printf("Analyzing log file: %s\n", *filePath)
	if *filterLevel != "" {
		fmt.Printf("Filtering by level: %s\n", *filterLevel)
	}
	if *pattern != "" {
		fmt.Printf("Filtering by pattern: %s\n", *pattern)
	}
	fmt.Println()

	stats, entries, err := analyzer.analyzeFile()
	if err != nil {
		fmt.Printf("Error analyzing file: %v\n", err)
		os.Exit(1)
	}

	// Show results
	if *showStats {
		analyzer.printStats(stats)
	}

	if *showErrors {
		analyzer.printErrors(stats)
	}

	if *showEntries {
		if len(entries) == 0 {
			fmt.Println("No entries match the specified filters.")
		} else {
			if *limit > 0 && len(entries) >= *limit {
				fmt.Printf("Showing first %d entries (use -limit 0 to show all):\n", *limit)
			}
			analyzer.printEntries(entries)
		}
	}

	// Summary
	fmt.Printf("\nAnalysis complete. Processed %d lines", stats.TotalLines)
	if len(entries) != stats.TotalLines {
		fmt.Printf(", %d entries match filters", len(entries))
	}
	fmt.Println(".")
}

func showUsage() {
	fmt.Println("Log Analyzer - Analyze log files for patterns and statistics")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  loganalyzer -file <path> [options]")
	fmt.Println()
	fmt.Println("Required:")
	fmt.Println("  -file string      Path to log file to analyze")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -level string     Filter by log level (DEBUG, INFO, WARN, ERROR, FATAL)")
	fmt.Println("  -pattern string   Filter entries containing this text")
	fmt.Println("  -limit int        Limit number of entries to show (default: 0 = no limit)")
	fmt.Println("  -stats            Show statistics summary (default: true)")
	fmt.Println("  -errors           Show top error patterns (default: false)")
	fmt.Println("  -entries          Show filtered log entries (default: false)")
	fmt.Println("  -help             Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  loganalyzer -file app.log                    # Show basic statistics")
	fmt.Println("  loganalyzer -file app.log -errors            # Show error patterns")
	fmt.Println("  loganalyzer -file app.log -entries -limit 50 # Show first 50 entries")
	fmt.Println("  loganalyzer -file app.log -level ERROR       # Show only ERROR level")
	fmt.Println("  loganalyzer -file app.log -pattern \"database\" # Filter by keyword")
	fmt.Println("  loganalyzer -file app.log -level ERROR -entries -errors # Errors + patterns")
	fmt.Println()
	fmt.Println("Supported Log Formats:")
	fmt.Println("  2023-01-15 10:30:45 [INFO] Application started")
	fmt.Println("  15/01/2023 10:30:45 ERROR Database connection failed")
	fmt.Println("  [2023-01-15T10:30:45] WARN: Memory usage high")
}