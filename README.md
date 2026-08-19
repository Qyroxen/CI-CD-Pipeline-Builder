# CI/CD Pipeline Builder

Build and manage CI/CD pipelines with a simple CLI - GitHub Actions, GitLab CI, and more.

[![Go Version](https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](http://makeapullrequest.com)
[![CI](https://github.com/Qyroxen/ci-cd-pipeline-builder/actions/workflows/ci.yml/badge.svg)](https://github.com/Qyroxen/ci-cd-pipeline-builder/actions/workflows/ci.yml)

> Build and manage CI/CD pipelines with a simple CLI - GitHub Actions, GitLab CI, and more.

## What is it?

CI/CD Pipeline Builder is a command-line tool built with Go that helps developers build and manage ci/cd pipelines with a simple cli - github actions, gitlab ci, and more. It's designed to be fast, reliable, and easy to use.

## Why?

Every developer needs ci/cd pipeline builder — but existing tools are either too complex, too slow, or require cloud dependencies. We built CI/CD Pipeline Builder to be:
- **Fast** — Written in Go for maximum performance
- **Offline** — No cloud dependencies, your data stays on your machine
- **Simple** — Clean CLI interface with sensible defaults
- **Extensible** — Easy to customize and integrate into your workflow

## Features

- **Pipeline template generation** — Pipeline template generation
- **Multi-platform support** — Multi-platform support
- **Secret management** — Secret management
- **Parallel execution** — Parallel execution
- **Rollback capabilities** — Rollback capabilities
- **Integration with popular services** — Integration with popular services

## Quick Start

### Prerequisites

- Go 1.23 or later

### Install

```bash
# Install with go install
go install github.com/Qyroxen/ci-cd-pipeline-builder@latest

# Or build from source
git clone https://github.com/Qyroxen/ci-cd-pipeline-builder.git
cd ci-cd-pipeline-builder
go build -o ci-cd-pipeline-builder .
```

### Usage

```bash
# Basic usage
.ci-cd-pipeline-builder --help

# Example
./ci-cd-pipeline-builder create --platform github --template go
```

## Output

```
CI/CD Pipeline Builder v1.0.0

Scanning...

✓ Analysis complete
✓ Results ready

{
  "status": "success",
  "results": [...]
}
```

## Configuration

Create a `.config.yaml` file in your project root:

```yaml
# Configuration options
verbose: true
output: json
timeout: 30s
```

## CLI Flags

```
ci/cd pipeline builder [command]

Flags:
  --path string      Target path (default ".")
  --format string    Output format: json, text (default "text")
  --verbose          Enable verbose output
  --config string    Config file path
  --output string    Output file path
```

## Examples

### Basic Example

```bash
.ci-cd-pipeline-builder --path ./src
```

### Advanced Example

```bash
.ci-cd-pipeline-builder --path ./src --format json --output report.json --verbose
```

### CI/CD Integration

```yaml
# .github/workflows/ci.yml
- name: Run CI/CD Pipeline Builder
  run: |
    go install github.com/Qyroxen/ci-cd-pipeline-builder@latest
    ci-cd-pipeline-builder --path . --format json --output report.json
```

## Documentation

- [Getting Started](docs/getting-started.md)
- [Configuration](docs/configuration.md)
- [API Reference](docs/api-reference.md)
- [Examples](examples/)
- [Contributing](CONTRIBUTING.md)

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Author

**Qyroxen** - [GitHub](https://github.com/Qyroxen)

---

**Found this useful?** Give it a ⭐ on GitHub!
