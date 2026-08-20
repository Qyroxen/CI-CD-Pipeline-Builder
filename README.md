# CI CD Pipeline Builder

![CI](https://github.com/Qyroxen/CI-CD-Pipeline-Builder/actions/workflows/ci.yml/badge.svg)
![CodeQL](https://github.com/Qyroxen/CI-CD-Pipeline-Builder/actions/workflows/codeql.yml/badge.svg)
![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-yellow.svg)
![Stars](https://img.shields.io/github/stars/Qyroxen/CI-CD-Pipeline-Builder?style=social)
![Issues](https://img.shields.io/github/issues/Qyroxen/CI-CD-Pipeline-Builder)
![PRs](https://img.shields.io/github/issues-pr/Qyroxen/CI-CD-Pipeline-Builder)

> A production-ready CLI tool built with Go

[![Star Badge](https://img.shields.io/github/stars/Qyroxen/CI-CD-Pipeline-Builder?style=social)](https://github.com/Qyroxen/CI-CD-Pipeline-Builder/stargazers)

## What is it?

CI CD Pipeline Builder is a production-ready CLI tool built with Go. It provides powerful functionality with a beautiful terminal interface.

## Features

- Fast and efficient (written in Go)
- Beautiful CLI with colored output
- Comprehensive documentation
- GitHub Actions CI/CD
- CodeQL security analysis
- Dependabot for dependency updates
- MIT Licensed
- Fully offline - zero cloud dependency

## Quick Start

```bash
# Install
git clone https://github.com/Qyroxen/CI-CD-Pipeline-Builder.git
cd CI-CD-Pipeline-Builder
go build -o cicdpipelinebuilder .

# Run
./cicdpipelinebuilder --help
```

## CLI Usage

```bash
# Basic usage
./cicdpipelinebuilder

# With flags
./cicdpipelinebuilder --verbose --output json

# Get help
./cicdpipelinebuilder --help
```

## Examples

```bash
# Example 1
./cicdpipelinebuilder example1

# Example 2
./cicdpipelinebuilder example2 --flag value
```

## Development

```bash
# Run tests
go test ./...

# Build
go build -o cicdpipelinebuilder .

# Lint
golangci-lint run

# Security scan
codeql analyze
```

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## Security

For security vulnerabilities, please see [SECURITY.md](SECURITY.md).

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

<p align="center">
  <a href="https://github.com/Qyroxen/CI-CD-Pipeline-Builder/stargazers">
    <img src="https://img.shields.io/github/stars/Qyroxen/CI-CD-Pipeline-Builder?style=social" alt="Star this repo">
  </a>
  <a href="https://github.com/Qyroxen/CI-CD-Pipeline-Builder/forks">
    <img src="https://img.shields.io/github/forks/Qyroxen/CI-CD-Pipeline-Builder?style=social" alt="Fork this repo">
  </a>
  <a href="https://github.com/Qyroxen/CI-CD-Pipeline-Builder/issues">
    <img src="https://img.shields.io/github/issues/Qyroxen/CI-CD-Pipeline-Builder" alt="Issues">
  </a>
  <a href="https://github.com/Qyroxen/CI-CD-Pipeline-Builder/pulls">
    <img src="https://img.shields.io/github/issues-pr/Qyroxen/CI-CD-Pipeline-Builder" alt="Pull Requests">
  </a>
</p>
