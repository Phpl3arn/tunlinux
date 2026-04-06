# Tun Linux Backend

Professional Go backend for the Tun Linux distribution with PostgreSQL database, TUR (Tun User Repository) package system, secure download infrastructure, and CI/CD pipeline.

## Project Structure

```
backend/
├── cmd/server/          # Entry point
├── internal/
│   ├── config/         # Configuration management
│   ├── database/       # PostgreSQL setup
│   ├── migrations/     # SQL migrations
│   ├── model/          # Data models
│   ├── repository/     # Database layer
│   ├── service/        # Business logic
│   ├── handler/        # HTTP handlers
│   ├── middleware/     # Security & auth
│   └── router/         # Route definitions
├── deployments/
│   └── nginx/          # Nginx config
├── Dockerfile          # Container image
├── docker-compose.yml  # Multi-container setup
├── go.mod/go.sum       # Dependencies
└── Makefile           # Build commands
```

## Features

✅ **Tun User Repository (TUR)** - AUR-style package system
✅ **Tool Directory** - 300+ security tools catalog
✅ **Package Management** - Build sandbox, GPG signing, checksum verification
✅ **ISO Releases** - Version management with mirrors
✅ **Security Advisories** - CVE tracking system
✅ **JWT Authentication** - Token-based auth
✅ **Rate Limiting** - IP-based DoS protection
✅ **CORS & Security Headers** - Industry-standard security
✅ **PostgreSQL Database** - Persistent storage
✅ **Docker Ready** - Production deployment

## Quick Start

### Prerequisites
- Go 1.25+
- Docker & Docker Compose
- PostgreSQL 17+ (or use Docker)

### Local Development

1. **Clone and setup**
   ```bash
   cd backend
   cp .env.example .env
   ```

2. **Start database**
   ```bash
   make docker-up
   ```

3. **Run server**
   ```bash
   make dev
   ```

4. **Access API**
   - Health: `http://localhost:8080/health`
   - API: `http://localhost:8080/api/v1/*`

### Docker Deployment

```bash
# Start all services
make docker-up

# Rebuild after changes
make docker-rebuild

# View logs
make docker-logs

# Stop services
make docker-down
```

## API Endpoints

### Public
- `GET /api/v1/tools` - List all tools
- `GET /api/v1/tools/:slug` - Get tool details
- `GET /api/v1/packages` - List packages
- `GET /api/v1/releases/latest` - Latest ISO
- `GET /api/v1/mirrors` - Mirror list

### Authenticated (JWT)
- `POST /api/v1/packages` - Submit package
- `PUT /api/v1/packages/:name/vote` - Vote on package

### Admin
- `DELETE /api/v1/admin/packages/:name` - Remove package
- `POST /api/v1/admin/releases` - Create release

## Environment Variables

```env
PORT=8080
DATABASE_URL=postgres://tun:tun@localhost:5432/tunlinux?sslmode=disable
JWT_SECRET=your-secret-key-change-in-production
ALLOWED_ORIGINS=http://localhost:3000,https://tunlinux.org
ENVIRONMENT=development
GPG_KEY_PATH=/etc/tun/signing-key.gpg
MIRROR_BASE_URL=https://mirror.tunlinux.org
```

## Database Migrations

Migrations run automatically on container startup. Manual run:
```bash
make db-migrate
```

Files:
- `001_create_tools.sql` - Tools and categories
- `002_create_packages.sql` - TUR packages
- `003_create_releases.sql` - ISO and mirrors
- `004_create_advisories.sql` - Security advisories
- `005_create_audit_log.sql` - Audit logging

## Testing

```bash
make test
```

## Build & Deploy

```bash
# Build binary
make build

# Run locally
make run

# Clean
make clean
```

## Security

- ✅ HTTPS/TLS encryption
- ✅ Content Security Policy (CSP)
- ✅ CORS validation
- ✅ Rate limiting (30 req/min per IP)
- ✅ JWT token validation
- ✅ SQL injection prevention (parameterized queries)
- ✅ XSS protection via security headers

## Next Steps

1. **Production SSL** - Add Let's Encrypt certificates in `nginx/tun.conf`
2. **Database Backup** - Configure PostgreSQL backups
3. **CI/CD Pipeline** - Setup GitHub Actions/GitLab CI
4. **GPG Signing** - Generate signing keys for packages  
5. **Monitoring** - Add logging and metrics

## Contributing

See [CONTRIBUTING.md](../CONTRIBUTING.md)

## License

MIT License - See [LICENSE](../LICENSE)
