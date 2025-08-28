# Contributing to Caching Proxy

Thank you for your interest in contributing to the Caching Proxy project! This document provides guidelines and information for contributors.

## Getting Started

### Prerequisites
- Docker and Docker Compose
- Go 1.21+ (for local development)
- Python 3.8+ (for control plane development)
- Node.js 16+ (for dashboard development)

### Setup Development Environment
1. Clone the repository
2. Run `docker compose up -d` to start all services
3. Access the dashboard at http://localhost:3001

## Development Workflow

### Making Changes
1. Create a feature branch from `main`
2. Make your changes
3. Test locally using `docker compose up -d --build`
4. Run the test client: `docker compose exec go-proxy ./client`
5. Submit a pull request

### Code Style
- **Go**: Follow standard Go formatting (`gofmt`)
- **Python**: Follow PEP 8
- **JavaScript/React**: Use consistent formatting
- **Docker**: Follow best practices for multi-stage builds

### Testing
- Ensure all services start correctly
- Test cache hit/miss scenarios
- Verify metrics are collected in Prometheus
- Check dashboard displays correctly

## Project Structure

```
├── cmd/                    # Go client and server entry points
├── control_plane/          # FastAPI control plane
├── dashboard/              # React dashboard
├── monitoring/             # Prometheus and Grafana configs
├── proto/                  # Protocol buffer definitions
├── server/                 # Go proxy server implementation
└── docker-compose.yml      # Service orchestration
```

## Common Issues

### Redis Connection
- Ensure Redis service is running: `docker compose ps redis`
- Check environment variables in docker-compose.yml

### Dashboard Issues
- Verify Nginx configuration in dashboard/nginx.conf
- Check browser console for errors
- Ensure Prometheus metrics are accessible

### Build Issues
- Clear Docker cache: `docker system prune -a`
- Rebuild specific service: `docker compose build <service>`

## Questions?

Feel free to open an issue for:
- Bug reports
- Feature requests
- Documentation improvements
- General questions

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
