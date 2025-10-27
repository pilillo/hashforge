# Hashforge

A collection of probabilistic data structures implemented in Go with thread-safety guarantees.

## Overview

Hashforge provides efficient, thread-safe implementations of commonly used probabilistic data structures:

- **Bloom Filter**: Space-efficient probabilistic data structure for membership testing
- **Count-Min Sketch**: Probabilistic data structure for frequency estimation
- **Count Sketch**: Improved frequency estimation with better accuracy for heavy hitters
- **Skip List**: Probabilistic alternative to balanced trees for ordered data
- **HyperLogLog**: Cardinality estimation with minimal memory usage

## Features

- **Thread-Safe**: All data structures use `sync.RWMutex` for safe concurrent access
- **Standard Library**: Built primarily with Go standard library
- **Well-Tested**: Comprehensive unit tests for correctness and concurrency
- **Well-Documented**: Each package includes detailed documentation and usage examples

## Installation

```bash
go get github.com/pilillo/hashforge
```

## Quick Start

See individual package READMEs for detailed usage:

- [Bloom Filter](./bloom/README.md)
- [Count-Min Sketch](./countmin/README.md)
- [Count Sketch](./countsketch/README.md)
- [Skip List](./skiplist/README.md)
- [HyperLogLog](./hyperloglog/README.md)

## Project Structure

```
hashforge/
├── bloom/          # Bloom Filter implementation
├── countmin/       # Count-Min Sketch implementation
├── countsketch/    # Count Sketch implementation
├── skiplist/       # Skip List implementation
├── hyperloglog/    # HyperLogLog implementation
└── interfaces.go   # Common interfaces
```

## License

MIT License - see LICENSE file for details

