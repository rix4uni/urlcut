package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/rix4uni/urlcut/banner"
	"github.com/spf13/pflag"
)

func hasFileExtension(segment string) bool {
	return strings.Contains(segment, ".")
}

func truncateSegment(segment string, maxLen int) string {
	if maxLen <= 0 || len(segment) <= maxLen {
		return segment
	}
	return segment[:maxLen]
}

func cleanUrl(s string) string {
	invalidChars := []string{`"`, `'`, `,`, `$`, `!`, `;`, `...`, `\n`, `\r`, `<`, `>`, `|`, ` `}
	for _, char := range invalidChars {
		s = strings.ReplaceAll(s, char, "")
	}
	return s
}

func hasDigits(s string) bool {
	for _, char := range s {
		if char >= '0' && char <= '9' {
			return true
		}
	}
	return false
}

func hasMultipleProtocols(s string) bool {
	httpCount := strings.Count(s, "http://")
	httpsCount := strings.Count(s, "https://")
	return (httpCount + httpsCount) > 1
}

func main() {
	depthStr := pflag.String("depth", "1", "Number of path levels to include, or 'all' for full hierarchy")
	domain := pflag.Bool("domain", false, "Include base domain (no path) in output")
	length := pflag.Int("length", 15, "Maximum length for each path segment (0 for no limit)")
	noDigit := pflag.Bool("nodigit", false, "Skip URLs containing digits/numbers")
	silent := pflag.Bool("silent", false, "Silent mode")
	version := pflag.Bool("version", false, "Print the version of the tool and exit")
	pflag.Parse()

	if *version {
		banner.PrintBanner()
		banner.PrintVersion()
		os.Exit(0)
	}

	if !*silent {
		banner.PrintBanner()
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		raw := scanner.Text()
		raw = cleanUrl(raw)
		if hasMultipleProtocols(raw) {
			continue
		}
		if *noDigit && hasDigits(raw) {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil {
			continue
		}

		parts := strings.Split(strings.Trim(u.Path, "/"), "/")

		var maxDepth int
		if *depthStr == "all" {
			maxDepth = len(parts)
		} else {
			maxDepth, err = strconv.Atoi(*depthStr)
			if err != nil {
				continue
			}
			if maxDepth > len(parts) {
				maxDepth = len(parts)
			}
		}

		if *domain {
			fmt.Println(u.Scheme + "://" + u.Host)
		}

		for d := 1; d <= maxDepth; d++ {
			if hasFileExtension(parts[d-1]) {
				continue
			}
			// Truncate segments if length limit is set
			truncatedParts := make([]string, d)
			for i := 0; i < d; i++ {
				truncatedParts[i] = truncateSegment(parts[i], *length)
			}
			newPath := "/" + strings.Join(truncatedParts, "/")
			fmt.Println(u.Scheme + "://" + u.Host + newPath)
		}
	}
}
