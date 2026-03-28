# go-password-validator

A Go library for validating passwords with customizable strength requirements.

## Features

- Configurable password strength rules
- Support for minimum length requirements
- Character complexity checks (uppercase, lowercase, numbers, special characters)
- Easy-to-use API

## Installation

```bash
go get github.com/yourusername/go-password-validator
```

## Usage

```go
package main

import (
  "fmt"
  "github.com/jermzblake/go-password-validator"
)

func main() {
  validator := passwordvalidator.New()
  err := validator.Validate("MyPassword123!")
  if err != nil {
    fmt.Println("Password validation failed:", err)
  }
}
```

## Requirements

- Go 1.16 or higher

## License

MIT
