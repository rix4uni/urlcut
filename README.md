## urlcut

A Go CLI tool to extract progressively deeper URL path segments from stdin.

## Why urlcut?

Instead of running multiple `cut` commands to extract different depth levels of a URL path:

```console
# Inefficient - reads file multiple times
cat urls.txt | cut -d"/" -f1-4  # depth 1
cat urls.txt | cut -d"/" -f1-5  # depth 2
```

Use `urlcut` to read the file **once** and output any depth level:

```console
# Efficient - single pass through the file
cat urls.txt | urlcut --depth 1
cat urls.txt | urlcut --depth 2
```

## Why urlcut for Bug Bounty?

**Real-world discovery technique:** Technology fingerprinting browser extensions like [Wappalyzer](https://www.wappalyzer.com/) often detect **nothing** on the root domain, but reveal critical services on deeper paths.

### The Discovery Workflow

1. **Root domain - No tech detected**
   - Visit `https://example.com` in browser with Wappalyzer extension
   - Result: No technology detected

2. **Run Katana to crawl URLs, then extract different depths:**
   ```console
   $ katana -u https://example.com -silent | urlcut --depth all | sort -u
   https://example.com/api
   https://example.com/api/v1
   https://example.com/script
   https://example.com/admin
   ```

3. **Visit each path in browser and check Wappalyzer:**
   - Visit `https://example.com/script` → **Jenkins detected!**
   - Visit `https://example.com/api/swagger` → **Swagger UI detected!**

### Vulnerabilities Found with This Technique

| Technology | Path Depth | Vulnerability |
|------------|-----------|---------------|
| **Jenkins** | `/script` (depth 1) | [Unauthenticated Jenkins RCE](https://raw.githubusercontent.com/rix4uni/custom-nuclei-templates/refs/heads/main/unauthenticated-jenkins-rce.yaml) |
| **Swagger UI** | `/api/swagger` (depth 2) | API exposure, authentication bypass |
| **IIS Windows Server** | `/admin` (depth 1) | Directory traversal, misconfigurations |
| **Spring Boot Actuator** | `/actuator/health` (depth 1) | Sensitive data exposure |

### The Problem urlcut Solves

Sometimes the vulnerable tech is at depth 1:
- `https://example.com/admin` → Exposed admin panel

Sometimes at depth 2:
- `https://example.com/api/swagger` → API documentation leak

**Without urlcut:** You'd have to guess the depth or run multiple tools.

**With urlcut:** Extract all depths automatically and scan them systematically.

```console
# Extract all depths and scan with nuclei
$ cat urls.txt | urlcut --depth all | nuclei -t exposures/
```

## Installation

### Install via Go
```yaml
go install github.com/rix4uni/urlcut@latest
```

### Download Prebuilt Binaries
```yaml
wget https://github.com/rix4uni/urlcut/releases/download/v0.0.2/urlcut-linux-amd64-0.0.2.tgz
tar -xvzf urlcut-linux-amd64-0.0.2.tgz
rm -rf urlcut-linux-amd64-0.0.2.tgz
mv urlcut ~/go/bin/urlcut
```

Or download the [latest release](https://github.com/rix4uni/urlcut/releases) for your platform.

### Compile from Source
```yaml
git clone --depth 1 https://github.com/rix4uni/urlcut.git
cd urlcut; go install
```

## Usage
```console
Usage of urlcut:
      --depth string   Number of path levels to include, or 'all' for full hierarchy (default "1")
      --silent         Silent mode
      --version        Print the version of the tool and exit
```

## Usage Examples
```console
# Single URL via echo
echo "https://example.com/collections/item-name" | urlcut --depth 1

# Multiple URLs from file
cat urls.txt | urlcut --depth 2

# Using built binary
urlcut --depth 3 < urls.txt
```

## Flags

- `--depth` - Number of path levels to include, or `all` for full hierarchy (default: 1)
- `--domain` - Include base domain (no path) in output
- `--silent` - Silent mode (suppress banner)
- `--version` - Print version and exit

## Examples

### Depth 1 (first path segment)

```console
$ echo "https://example.com/collections/mix-me-bhalfern" | urlcut --depth 1
https://example.com/collections
```

### Depth 2 (first two path segments)

```console
$ echo "https://example.com/collections/mix-me-bhalfern" | urlcut --depth 2
https://example.com/collections
https://example.com/collections/mix-me-bhalfern
```

### Depth all (entire hierarchy)

```console
$ echo "https://example.com/a/b/c/d/e" | urlcut --depth all
https://example.com/a
https://example.com/a/b
https://example.com/a/b/c
https://example.com/a/b/c/d
https://example.com/a/b/c/d/e
```

### Include Base Domain (--domain)

Useful when you want to scan the root domain along with deeper paths:

```console
$ echo "https://example.com/api" | urlcut --domain --depth all
https://example.com
https://example.com/api

$ echo "https://example.com/api/users" | urlcut --domain --depth 2
https://example.com
https://example.com/api
https://example.com/api/users
```

### File Extension Filtering

`urlcut` automatically detects file extensions and only outputs directory paths.

```console
$ echo "https://example.com/collections/mix-me-bhalfern.php" | urlcut --depth all
https://example.com/collections
```

Notice: `/collections/mix-me-bhalfern.php` is skipped because it ends with `.php` (a file, not a directory).

### Multiple URLs from file

**urls.txt:**
```
https://example.com/collections/mix-me-bhalfern
https://example.com/blog/posts/article-title
https://example.com/products/electronics/phones
```

```console
$ cat urls.txt | urlcut --depth 1
https://example.com/collections
https://example.com/blog
https://example.com/products

$ cat urls.txt | urlcut --depth 2
https://example.com/collections
https://example.com/collections/mix-me-bhalfern
https://example.com/blog
https://example.com/blog/posts
https://example.com/products
https://example.com/products/electronics
```

## How It Works

1. Reads URLs from **stdin** (supports piping)
2. Parses each URL using Go's `net/url` package
3. Splits the path by `/` delimiter
4. Detects and skips segments with file extensions (e.g., `.php`, `.html`)
5. Reconstructs and prints progressively deeper directory paths up to the requested depth

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
