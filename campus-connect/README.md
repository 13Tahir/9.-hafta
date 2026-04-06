# CampusConnect

**Öğrenci:** tahir doğan
**Okul No:** 24080410005

Üniversite etkinlik platformu — NestJS + Go polyglot backend.

## Teknolojiler
- NestJS (TypeScript) — REST + GraphQL
- Go — Notification + Analytics
- PostgreSQL — Veritabanı

## Kurulum
### Gereksinimler
- Node.js 18+, Go 1.21+, PostgreSQL 15+

### NestJS Service
```bash
cd nestjs-service
npm install
cp .env.example .env   # Değerleri düzenle
npx prisma migrate dev
npm run start:dev
```

### Go Service
```bash
cd go-service
go mod download
cp .env.example .env
go run main.go
```

## API Endpoints
| Metot | Path | Açıklama |
|-------|------|----------|
| POST  | /api/v1/auth/register | Kullanıcı oluştur |
| POST  | /api/v1/auth/login | Giriş yap ve token al |
| GET   | /api/v1/users | Kullanıcı listesi |
| GET   | /api/v1/users/:id | Kullanıcı detay |
| GET   | /api/v1/events | Etkinlik listesi |
| GET   | /api/v1/events/:id | Etkinlik detay |
| POST  | /api/v1/events | Yeni etkinlik (Auth) |
| GET   | /api/v1/analytics/popular | (Go) Popüler etkinlikler |
| GET   | /api/v1/analytics/categories| (Go) Kategori dağılımı |
| GET   | /api/v1/analytics/weekly | (Go) Haftalık katılım |
| GET   | /api/v1/notifications | (Go) Bildirim listesi (API Key) |

## Örnek Kullanım
```bash
curl -X POST http://localhost:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Ali","email":"ali@mail.com","password":"123456"}'
```

## Mimari Kararlar
- **NestJS & Go:** Ana iş mantığı ve API operasyonları için NestJS tercih edilmiş, GraphQL desteği sağlanmıştır. Performans ve asenkron işlemler (analytics/notifications) için Go dili kullanılmıştır.
- **Webhook Integration:** Servisler arası asenkron iletişim için HTTP Webhook(HMAC imzalı) kullanılmıştır.
- **Güvenlik:** JWT tabanlı kimlik doğrulama(NestJS) ve API Key tabanlı servis koruması(Go) uygulanmıştır.
