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

func main() {
	depthStr := pflag.String("depth", "1", "Number of path levels to include, or 'all' for full hierarchy")
	silent := pflag.Bool("silent", false, "Silent mode")
	version := pflag.Bool("version", false, "Print the version of the tool and exit")
	domain := pflag.Bool("domain", false, "Include base domain (no path) in output")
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
			newPath := "/" + strings.Join(parts[:d], "/")
			fmt.Println(u.Scheme + "://" + u.Host + newPath)
		}
	}
}
