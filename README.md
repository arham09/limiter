# Rate Limiter

A high-performance, flexible rate limiting library for Go applications with support for both in-memory and Redis-based storage backends.

## Features

- 🚀 **High Performance** - Sliding window algorithm with efficient memory usage
- 💾 **Multiple Backends** - In-memory and Redis storage support
- ⚡ **Sliding Window** - Accurate rate limiting with time-weighted calculations
- 🔧 **Flexible** - Configurable rates and time windows
- 📦 **Lightweight** - Minimal dependencies, easy integration

## Installation

```bash
go get github.com/arham09/limiter
```

## Architecture

The rate limiter uses a sliding window algorithm with the following components:

### Core Components

1. **Limiter** - Main rate limiting interface
2. **Store** - Storage abstraction (memory or Redis)
3. **Result** - Rate limiting response metadata

### Sliding Window Algorithm

The implementation uses a sophisticated sliding window approach:

- **Time Windows**: Divides time into discrete windows based on the configured duration
- **Weight Calculation**: Applies time-based weighting to previous window requests
- **Current + Previous**: Considers both current and previous windows for smooth transitions

The weight calculation ensures that older requests have less impact as they age out of the current window.

## Storage Backends

### Memory Store

- **Use Case**: Single-process applications, development, testing
- **Features**: Thread-safe, automatic cleanup
- **Limitations**: Not distributed, data lost on restart

### Redis Store

- **Use Case**: Distributed systems, production environments
- **Features**: Distributed counting, persistent data
- **Requirements**: Redis server (v6.0+ recommended)

## Configuration

### Choosing Rate Limits

Consider these factors when setting rate limits:

- **Business requirements**: What's a reasonable usage pattern?
- **System capacity**: What can your infrastructure handle?
- **User experience**: Balance between protection and usability?
- **Security needs**: Prevent abuse while allowing legitimate use

### Common Rate Limit Patterns

- **Authentication endpoints**: 5 requests per minute
- **Standard API endpoints**: 100 requests per minute
- **Heavy operations** (export, reports): 10 requests per hour
- **Premium users**: 1000 requests per minute

## Testing

Run the test suite:

```bash
go test -v
```

Run tests with coverage:

```bash
go test -v -cover
```

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature-name`
3. Make your changes and add tests
4. Run tests: `go test -v`
5. Submit a pull request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

For questions, issues, or contributions, please open an issue on GitHub.