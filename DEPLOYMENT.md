# Tun Linux - DEPLOYMENT GUIDE

## Deployment Adımları

### 1. Backend Kurulumu

#### Docker ile (Önerilen)
```bash
cd backend
cp .env.example .env
# .env dosyasını düzenle (JWT_SECRET vb.)

make docker-up
```

#### Local Geliştirme
```bash
cd backend
go mod download
DATABASE_URL="postgres://tun:tun@localhost:5432/tunlinux?sslmode=disable" make dev
```

### 2. Frontend API Bağlantısı

#### tur.html Güncellemesi
```html
<!-- tur.html -->
<script src="/static/js/api.js" type="module"></script>
<script type="module">
  import TunAPI from '/static/js/api.js';

  // Araçları yükle
  async function loadTools() {
    try {
      const data = await TunAPI.getTools(1, 100);
      console.log('Tools loaded:', data);
      // UI'ı doldur...
    } catch (err) {
      console.error('Error:', err);
    }
  }

  loadTools();
</script>
```

### 3. Production Deployment

#### Environment Variables
```bash
export DATABASE_URL="postgres://user:pass@prod-db:5432/tunlinux"
export JWT_SECRET="$(openssl rand -base64 32)"
export ALLOWED_ORIGINS="https://tunlinux.org"
export ENVIRONMENT="production"
```

#### Docker Compose Production
```bash
docker-compose -f docker-compose.yml up -d

# SSL sertifikaları ekle (Let's Encrypt)
# nginx/tun.conf'u güncellemeliysin
```

#### Nginx SSL Setup
```bash
# Let's Encrypt ile sertifika al
sudo certbot certonly --standalone -d tunlinux.org -d www.tunlinux.org

# nginx/tun.conf'ta uncomment et:
# ssl_certificate /etc/letsencrypt/live/tunlinux.org/fullchain.pem;
# ssl_certificate_key /etc/letsencrypt/live/tunlinux.org/privkey.pem;

docker-compose restart nginx
```

### 4. Database Yedekleme

```bash
# PostgreSQL dump al
docker-compose exec db pg_dump -U tun tunlinux > backup.sql

# Restore
docker-compose exec -T db psql -U tun tunlinux < backup.sql
```

### 5. Monitoring

```bash
# Logs
make docker-logs

# Health check
curl http://localhost:8080/health

# API test
curl http://localhost:8080/api/v1/tools?limit=5
```

## API Endpoints TestOK

```bash
# Tools
curl http://localhost:8080/api/v1/tools
curl http://localhost:8080/api/v1/categories

# Packages
curl http://localhost:8080/api/v1/packages
curl http://localhost:8080/api/v1/packages/test-package

# Releases
curl http://localhost:8080/api/v1/releases/latest
curl http://localhost:8080/api/v1/mirrors

# Health
curl http://localhost:8080/health
```

## Sorun Giderme

### Database Bağlantı Hatası
```bash
# PostgreSQL container'ın çalışıyor mu kontrol et
docker ps | grep postgres

# Log'u göz at
docker logs tun-db

# Veritabanı erişebiliyor mu?
docker-compose exec db psql -U tun tunlinux -c "SELECT COUNT(*) FROM tools;"
```

### API Down
```bash
# Container aktif mi?
docker ps | grep tun-api

# Logs
docker logs tun-api

# Restart
docker-compose restart web
```

### Port Çatışması
```bash
# 8080 portu kullanımda mı?
lsof -i :8080

# Başka port kullan
PORT=8081 make run
```

## Sonraki Adımlar

- [ ] CI/CD Pipeline kurmak (GitHub Actions)
- [ ] GPG signing setup
- [ ] Mirror sunucuları eklemek
- [ ] Monitoring ve logging
- [ ] Automated backups
- [ ] Rate limit tuning
