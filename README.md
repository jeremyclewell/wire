# Wire Framework

A lightweight, specification-driven message passing framework for distributed systems.

## Overview

Wire is a minimalist framework for building distributed systems through structured message passing. It provides a simple, versioned protocol for component communication with strong type safety and validation.

## Features

- **Versioned Protocol**: Semantic versioning for message compatibility
- **Type-Safe Messages**: Strongly typed message structure with payload validation
- **Minimal Dependencies**: Built on Go standard library following YAGNI principles
- **Extensible**: Easy to add new message types and handlers

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Installation

```bash
go get github.com/jeremyclewell/wire
```

### Basic Usage

```go
package main

import (
    "github.com/jeremyclewell/wire/message"
    "github.com/jeremyclewell/wire/version"
)

func main() {
    // Create a versioned message
    msg := message.New("example.event", map[string]interface{}{
        "key": "value",
    })

    // Validate version compatibility
    if err := version.Validate("1.0.0"); err != nil {
        panic(err)
    }
}
```

## Project Structure

```
wire/
├── message/        # Core message types and operations
├── version/        # Version validation and compatibility
└── specs/          # Framework specifications and documentation
```

## Development

### Build

```bash
cd wire
make build
```

### Test

```bash
cd wire
make test
```

### Lint

```bash
cd wire
make lint
```

## Architecture

Wire follows a specification-driven development approach with comprehensive planning and validation phases. See the `specs/` directory for detailed design documentation.

## License

See LICENSE file for details.

## Contributing

Contributions welcome. Please follow the specification framework outlined in the project documentation.
