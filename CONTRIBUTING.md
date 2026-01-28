# Contributing to Golang Template

Thank you for your interest in contributing! This document provides guidelines for contributing to this project.

## 🎯 Project Goals

This project aims to be a production-ready backend template with:
- **Zero-dependency packages** that can be reused in any project
- **Clean architecture** with clear separation of concerns
- **Best practices** for Go development
- **Complete tooling** for development and deployment

## 📋 Before You Start

1. Read the [README.md](README.md) to understand the project structure
2. Review [PACKAGE_GUIDELINES.md](PACKAGE_GUIDELINES.md) for package development rules
3. Check existing issues and pull requests to avoid duplicates

## 🔧 Development Setup

### Prerequisites
- Go 1.21 or higher
- Make (optional but recommended)
- Git

### Setup Steps

```bash
# Clone the repository
git clone <repository-url>
cd golang-template

# Install dependencies
make install

# Install development tools
make tools

# Run tests
make test

# Build the project
make build
```

## 📝 Making Changes

### 1. Create a Branch

```bash
git checkout -b feature/your-feature-name
# or
git checkout -b fix/your-bug-fix
```

Branch naming conventions:
- `feature/` - New features
- `fix/` - Bug fixes
- `docs/` - Documentation updates
- `refactor/` - Code refactoring
- `test/` - Test additions/updates

### 2. Make Your Changes

#### For New Packages in `pkg/`
- **MUST** follow [PACKAGE_GUIDELINES.md](PACKAGE_GUIDELINES.md)
- **MUST** have zero internal dependencies
- **MUST** use interfaces for external dependencies
- **MUST** include tests
- **MUST** include documentation

#### For Other Changes
- Follow existing code style
- Add tests for new functionality
- Update documentation as needed
- Keep changes focused and atomic

### 3. Code Quality

Before committing, ensure:

```bash
# Format your code
make fmt

# Run linter
make lint

# Run vet
make vet

# Run tests
make test

# Check test coverage
make test-coverage
```

All checks should pass without errors.

### 4. Commit Your Changes

Follow conventional commits:

```bash
git commit -m "feat: add rate limiting package"
git commit -m "fix: correct validation logic in emailkit"
git commit -m "docs: update README with new examples"
git commit -m "refactor: remove internal dependencies from httpkit"
git commit -m "test: add unit tests for stringkit"
```

Commit message format:
- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation changes
- `style:` - Code style changes (formatting, etc.)
- `refactor:` - Code refactoring
- `test:` - Test additions or updates
- `chore:` - Build process or tooling changes

### 5. Push and Create Pull Request

```bash
git push origin feature/your-feature-name
```

Then create a pull request on GitHub with:
- Clear title describing the change
- Detailed description of what and why
- Reference any related issues
- Screenshots (if UI changes)

## ✅ Pull Request Checklist

- [ ] Code follows project style guidelines
- [ ] All tests pass (`make test`)
- [ ] No linter errors (`make lint`)
- [ ] Code is properly formatted (`make fmt`)
- [ ] New packages in `pkg/` have zero internal dependencies
- [ ] Documentation is updated
- [ ] Commit messages follow conventional commits
- [ ] PR description is clear and complete

## 🧪 Testing Guidelines

### Writing Tests

```go
// Example test structure
package mypackage_test

import (
    "testing"
    "mypackage"
)

func TestFunctionName(t *testing.T) {
    // Arrange
    input := "test"
    expected := "result"
    
    // Act
    result := mypackage.Function(input)
    
    // Assert
    if result != expected {
        t.Errorf("Expected %v, got %v", expected, result)
    }
}
```

### Test Coverage

- Aim for >80% coverage for new packages
- Test edge cases and error conditions
- Use table-driven tests when appropriate

```go
func TestValidation(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    bool
        wantErr bool
    }{
        {"valid email", "user@example.com", true, false},
        {"invalid email", "invalid", false, true},
        {"empty email", "", false, true},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := ValidateEmail(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("ValidateEmail() error = %v, wantErr %v", err, tt.wantErr)
            }
            if got != tt.want {
                t.Errorf("ValidateEmail() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

## 📚 Documentation Guidelines

### Package Documentation

Every package should have:

```go
// Package mypackage provides utilities for XYZ.
//
// This package is independent and can be used in any Go project.
//
// Example usage:
//
//     client := mypackage.NewClient(config)
//     result, err := client.DoSomething()
//     if err != nil {
//         // handle error
//     }
//
package mypackage
```

### Function Documentation

```go
// ProcessData processes the input data and returns the result.
// It returns an error if the input is invalid or processing fails.
//
// Parameters:
//   - data: The input data to process
//   - options: Configuration options for processing
//
// Returns:
//   - Processed result
//   - Error if processing fails
//
// Example:
//
//     result, err := ProcessData(myData, opts)
//     if err != nil {
//         log.Fatal(err)
//     }
//
func ProcessData(data []byte, options Options) (*Result, error) {
    // ...
}
```

## 🐛 Reporting Bugs

When reporting bugs, include:
- Clear description of the issue
- Steps to reproduce
- Expected behavior
- Actual behavior
- Go version and OS
- Relevant code snippets or logs

## 💡 Suggesting Features

When suggesting features:
- Explain the use case
- Describe the proposed solution
- Consider alternatives
- Think about backward compatibility

## 🎨 Code Style

- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` for formatting
- Use meaningful variable names
- Keep functions focused and small
- Avoid deep nesting
- Handle errors explicitly

### Example of Good Code Style

```go
// ✅ GOOD
func ProcessUser(ctx context.Context, userID string) (*User, error) {
    if userID == "" {
        return nil, ErrInvalidUserID
    }
    
    user, err := fetchUser(ctx, userID)
    if err != nil {
        return nil, fmt.Errorf("fetch user: %w", err)
    }
    
    if err := validateUser(user); err != nil {
        return nil, fmt.Errorf("validate user: %w", err)
    }
    
    return user, nil
}

// ❌ BAD
func ProcessUser(ctx context.Context, userID string) (*User, error) {
    if userID != "" {
        user, err := fetchUser(ctx, userID)
        if err == nil {
            if validateUser(user) == nil {
                return user, nil
            } else {
                return nil, errors.New("validation failed")
            }
        } else {
            return nil, err
        }
    }
    return nil, errors.New("invalid id")
}
```

## 🌍 Language Support

- Code and comments should be in English
- Documentation can include Persian (Farsi) translations
- Variable names must be in English
- Error messages should support i18n when applicable

## 📞 Getting Help

- Open an issue for questions
- Check existing documentation
- Review closed issues and PRs

## 📄 License

By contributing, you agree that your contributions will be licensed under the same license as the project.

---

Thank you for contributing! 🎉
