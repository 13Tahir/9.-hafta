CampusConnect — Polyglot API Platformu
NestJS + Go | REST + GraphQL | API Güvenliği | Gerçek Dünya Mimarisi


 Proje Tanıtımı
Üniversitede öğrenci toplulukları etkinlik düzenliyor. Kullanıcılar etkinliklere katılıyor, bildirim alıyor, istatistikleri görüyor. Sen bu platformun backend API'sini iki farklı dilde oluşturacaksın.


NestJS Service — Ana Backend
User CRUD, Event CRUD, GraphQL, JWT Auth


Go Service — Yardımcı Servis
Bildirim, analitik, rate limiting, API key

API Güvenliği
JWT, API Key, Rate Limiting, Input Validation


Servisler Arası İletişim
Webhook ile NestJS → Go bildirim akışı

requests.http Şablonu
Aşağıdaki şablonu requests.http dosyası olarak kaydedip endpoint'lerinize göre genişletin. VS Code kullanıcıları için REST Client eklentisini kurmanız önerilir (tek tıkla istek çalıştırma).

💡 Hem REST Hem GraphQL:
Tek bir requests.http dosyasında her iki mimariyi de test edebilirsiniz. REST istekleri standart HTTP formatında, GraphQL istekleri ise X-REQUEST-TYPE: GraphQL header'ı ile yazılır. VS Code REST Client eklentisi GraphQL query'lerini
otomatik olarak çok satırlı yazmanıza
izin verir.
requests.http — REST + GraphQL Birlikte
HTTP
### CampusConnect — Test İstekleri
# VS Code "REST Client" eklentisi ile çalıştırın
# Her ### bloğunun üstündeki "Send Request" butonuna tıklayın

### ========== Değişkenler ==========
@nestjs = http://localhost:3000
@go = http://localhost:8080
@apiKey = test-api-key-change-me
@token = eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...

### ========== REST API — NestJS ==========

### G1.1 — Yeni kullanıcı oluştur (201 beklenir)
POST {{nestjs}}/api/v1/users
Content-Type: application/json

{
  "name": "Ali Yılmaz",
  "email": "ali@test.com",
  "password": "123456"
}

### G1.2 — Duplicate email (409 Conflict beklenir)
POST {{nestjs}}/api/v1/users
Content-Type: application/json

{
  "name": "Ali 2",
  "email": "ali@test.com",
  "password": "654321"
}

### G1.5 — Olmayan kullanıcı (404 beklenir)
GET {{nestjs}}/api/v1/users/99999

### G2.2 — Event listesi pagination
GET {{nestjs}}/api/v1/events?page=1&limit=5

### G2.3 — Kategori filtresi
GET {{nestjs}}/api/v1/events?category=tech&city=istanbul

### G2.4 — Sıralama (tarihe göre azalan)
GET {{nestjs}}/api/v1/events?sort=date&order=desc

### G8.1 — Register
POST {{nestjs}}/api/v1/auth/register
Content-Type: application/json

{
  "name": "Test User",
  "email": "test@mail.com",
  "password": "password123"
}

### G8.2 — Login (JWT token döner)
POST {{nestjs}}/api/v1/auth/login
Content-Type: application/json

{
  "email": "test@mail.com",
  "password": "password123"
}

### G8.3 — Korumalı endpoint (JWT olmadan, 401 beklenir)
POST {{nestjs}}/api/v1/events
Content-Type: application/json

{
  "title": "Unauthorized"
}

### G8.4 — Korumalı endpoint (JWT ile, 201 beklenir)
POST {{nestjs}}/api/v1/events
Content-Type: application/json
Authorization: Bearer {{token}}

{
  "title": "Authorized Event",
  "description": "Test",
  "category": "tech",
  "city": "Istanbul",
  "date": "2025-07-01",
  "maxParticipants": 30
}

### ========== GraphQL — NestJS ==========
# X-REQUEST-TYPE: GraphQL header'ı sayesinde query çok satırlı yazılabilir
# REST Client otomatik olarak { "query": "..." } formatına sarar

### G3.1 — GraphQL: Tüm event'ler
POST {{nestjs}}/graphql
Content-Type: application/json
X-REQUEST-TYPE: GraphQL

query {
  events {
    id
    title
    category
    city
    date
  }
}

### G3.2 — GraphQL: Nested participants sorgusu (N+1 testi)
POST {{nestjs}}/graphql
Content-Type: application/json
X-REQUEST-TYPE: GraphQL

query {
  event(id: 1) {
    id
    title
    maxParticipants
    participants {
      id
      name
      email
    }
  }
}

### G3.3 — GraphQL: joinEvent mutation (variables ile)
POST {{nestjs}}/graphql
Content-Type: application/json
Authorization: Bearer {{token}}
X-REQUEST-TYPE: GraphQL

mutation JoinEvent($eventId: ID!) {
  joinEvent(eventId: $eventId) {
    id
    title
    participants {
      name
    }
  }
}

{
  "eventId": "1"
}

### G3.4 — GraphQL: leaveEvent mutation
POST {{nestjs}}/graphql
Content-Type: application/json
Authorization: Bearer {{token}}
X-REQUEST-TYPE: GraphQL

mutation LeaveEvent($eventId: ID!) {
  leaveEvent(eventId: $eventId)
}

{
  "eventId": "1"
}

### G3.5 — GraphQL: Kullanıcının katıldığı event'ler
POST {{nestjs}}/graphql
Content-Type: application/json
Authorization: Bearer {{token}}
X-REQUEST-TYPE: GraphQL

query {
  myEvents {
    id
    title
    date
  }
}

### G3.6 — GraphQL: createUser mutation
POST {{nestjs}}/graphql
Content-Type: application/json
X-REQUEST-TYPE: GraphQL

mutation CreateUser($input: CreateUserInput!) {
  createUser(input: $input) {
    id
    name
    email
  }
}

{
  "input": {
    "name": "Ayşe Demir",
    "email": "ayse@test.com",
    "password": "secret123"
  }
}

### ========== REST API — Go Service ==========

### G6.1 — Go Analytics: En popüler event'ler
GET {{go}}/api/v1/analytics/popular
X-API-Key: {{apiKey}}

### G6.2 — Go Analytics: Kategori dağılımı
GET {{go}}/api/v1/analytics/categories
X-API-Key: {{apiKey}}

### G6.3 — Go Analytics: Haftalık katılım
GET {{go}}/api/v1/analytics/weekly
X-API-Key: {{apiKey}}

### G7.1 — API Key yok (401 beklenir)
GET {{go}}/api/v1/notifications

### G7.2 — Yanlış API Key (401 beklenir)
GET {{go}}/api/v1/notifications
X-API-Key: wrong-key

### G7.3 — Doğru API Key (200 beklenir)
GET {{go}}/api/v1/notifications
X-API-Key: {{apiKey}}

### G5.1 — Webhook: Manuel event bildirim gönder
POST {{go}}/api/v1/webhooks/events
Content-Type: application/json
X-API-Key: {{apiKey}}
X-Webhook-Signature: sha256=...

{
  "event": "event.created",
  "data": {
    "id": 1,
    "title": "Docker Workshop",
    "date": "2025-07-15"
  }
}
💡 VS Code REST Client Kurulumu:
Extensions sekmesinde
"REST Client"
(yazar: Huachao Mao) eklentisini kurun. requests.http dosyasını açın, her ### bloğunun üstündeki
"Send Request"
butonuna tıklayın — yanıt sağ panelde açılır.

Neden .http?
Postman'in aksine dosya repo'da kalır, commit'lenir, versiyon kontrolü yapılır. Ekip arkadaşlarınız da aynı testleri çalıştırabilir.
📦 Docker Template'leri
Aşağıdaki dosyaları projenize ekleyip kendi yapınıza göre düzenleyin:

docker-compose.yml (Root dizin)
YAML
version: '3.8'

services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: campus
      POSTGRES_PASSWORD: campus123
      POSTGRES_DB: campusconnect
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U campus"]
      interval: 5s
      timeout: 5s
      retries: 5

  nestjs:
    build:
      context: ./nestjs-service
      dockerfile: Dockerfile
    ports:
      - "3000:3000"
    environment:
      DATABASE_URL: postgresql://campus:campus123@postgres:5432/campusconnect
      JWT_SECRET: super-secret-key-change-me
      GO_WEBHOOK_URL: http://go:8080/api/v1/webhooks/events
    depends_on:
      postgres:
        condition: service_healthy

  go:
    build:
      context: ./go-service
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    environment:
      DATABASE_URL: postgresql://campus:campus123@postgres:5432/campusconnect
      API_KEY: test-api-key-change-me
      WEBHOOK_SECRET: webhook-secret-change-me
    depends_on:
      postgres:
        condition: service_healthy

volumes:
  pgdata:
nestjs-service/Dockerfile
Dockerfile
FROM node:18-alpine

WORKDIR /app

# Bagimliliklari yukle
COPY package*.json ./
RUN npm install

# Kaynak kodu kopyala
COPY . .

# Prisma client olustur
RUN npx prisma generate

# Build
RUN npm run build

# Baslat (migration + start)
CMD ["sh", "-c", "npx prisma migrate deploy && node dist/main.js"]
go-service/Dockerfile
Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o main .

# --- Minimal calisma imaji ---
FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/main .
CMD ["./main"]
💡 Test Komutu:
docker-compose up -d && sleep 30 && curl http://localhost:3000/api/v1/users — Bu komut çalışıp yanıt alabiliyorsa projeniz hazırdır.
onus Görevler — +3 Puan
Bonus puanlar toplam nota eklenir. Zorunlu görevler tamamlanmadan bonus puanlanmaz.

Bonus A — RBAC (Rol Bazlı Erişim)
+1.0p
admin rolü: etkinlik siler, kullanıcı yönetir. user rolü: sadece kendi katılımını yönetir. Guard/middleware ile kontrol.

Bonus B — Go Concurrency
+1.0p
Webhook geldiğinde birden fazla işlemi goroutine ile paralel yap: DB'ye yaz + log dosyasına yaz + istatistik güncelle. WaitGroup veya channel ile senkronizasyon.

Bonus C — Test Coverage
+1.0p
En az 8 unit/integration test (NestJS veya Go). Handler/resolver testleri, edge case'ler (duplicate email, geçersiz input, rate limit aşımı).

🔧 Teknik Gereksinimler
Bileşen	NestJS Service	Go Service
Dil	TypeScript (strict mode)	Go 1.21+
Framework	NestJS 10+	net/http veya Gin
ORM / DB	Prisma	database/sql veya GORM
GraphQL	@nestjs/graphql + Apollo	—
Auth	JWT (@nestjs/jwt)	API Key middleware
Dokümantasyon	Swagger (@nestjs/swagger)	README + curl örnekleri
Veritabanı	PostgreSQL (paylaşımlı)
Port	3000	8080
📁 Beklenen Repo Yapısı
Klasör Yapısı
Tree
campus-connect/
├── README.md                  # Proje ana dökümantasyonu
├── .gitignore                 # Tüm repo için
├── docker-compose.yml         # (Bonus) Tüm servisleri ayağa kaldır
│
├── nestjs-service/
│   ├── package.json
│   ├── tsconfig.json
│   ├── .env.example             # Gerçek .env ASLA commit'lenmez
│   ├── prisma/
│   │   └── schema.prisma
│   ├── src/
│   │   ├── main.ts
│   │   ├── users/              # User module
│   │   ├── events/             # Event module
│   │   ├── auth/               # JWT Auth module
│   │   └── graphql/            # GraphQL resolver + schema
│   └── test/                   # (Bonus) Test dosyaları
│
├── go-service/
│   ├── go.mod
│   ├── go.sum
│   ├── .env.example
│   ├── main.go
│   ├── handlers/               # HTTP handler'lar
│   ├── middleware/              # API key, rate limiter
│   ├── models/                 # Struct tanımları
│   └── webhook/                # Webhook receiver
│
└── docs/                       # Ek dökümantasyon (opsiyonel)
🚫 .gitignore Kuralları
Puanlama kriteri: .gitignore eksik veya yanlış yapılandırılmışsa genel puandan -0.5 puan düşülür. Aşağıdaki dosyalar kesinlikle repoda bulunmamalıdır:

Beklenen .gitignore
.gitignore
# ===== Genel =====
.env
.env.local
.env.*.local
*.log
.DS_Store
Thumbs.db

# ===== Node.js / NestJS =====
node_modules/
dist/
.nest/
coverage/
*.tsbuildinfo

# ===== Go =====
go-service/tmp/
*.exe
*.test
*.out

# ===== IDE =====
.idea/
.vscode/
*.swp
*.swo

# ===== Docker =====
*.tar
docker-compose.override.yml

# ===== Database =====
*.sqlite
*.sqlite3
pgdata/
🚨 Kritik:
.env dosyası commit'lenirse
otomatik -0.5 puan
. Bunun yerine .env.example dosyası olmalıdır (gerçek değerler olmadan, sadece anahtar isimleri).
.gitignore Kontrol Listesi
Kontrol	Beklenen	Ceza
.env dosyası repoda yok	✔ .env.example mevcut	-0.5p (varsa)
node_modules/ repoda yok	✔ .gitignore'da tanımlı	-0.25p (varsa)
dist/ veya build çıktıları yok	✔ .gitignore'da tanımlı	-0.25p (varsa)
IDE dosyaları (.idea, .vscode) yok	✔ .gitignore'da tanımlı	-0.1p (varsa)
📜 README Standartları
🚨 ZORUNLU: README'de Kimlik Bilgisi!


README.md dosyanızın
en başında
(ilk 10 satırda) aşağıdaki bilgiler
mutlaka
bulunmalıdır:
# CampusConnect
Öğrenci:
Ad Soyad
Okul No:
2021XXX
Bu bilgiler
eksikse AI Agent projenizi değerlendirmeye almaz
ve otomatik olarak
0 puan
verilir. Bu kural tartışmasızdır — kontrol edin!
README şu bölümleri zorunlu olarak içermelidir:

⚠
Öğrenci Kimlik Bilgisi (ZORUNLU — İLK SATIRLARDA)
Öğrenci: Ad Soyad ve Okul No: 2021XXX — Eksikse tüm proje 0 puan!

1
Proje Başlığı & Açıklama
Projenin ne yaptığını 2-3 cümlede açıkla. Mimari diyagram veya teknoloji listesi ekle.

2
Kurulum Talimatları
Sıfırdan çalıştırma adımları: clone, install, env ayarı, DB migration, start. Hem NestJS hem Go servisi için ayrı ayrı.

3
Environment Variables
.env.example dosyasındaki değişkenlerin açıklaması. DATABASE_URL, JWT_SECRET, API_KEY, GO_WEBHOOK_URL vb.

4
API Endpoint Listesi
Her iki servis için tüm endpoint'ler, metot, path, kısa açıklama. Tablo formatında.

5
Örnek Request / Response
En az 5 endpoint için curl komutu + beklenen JSON yanıtı. Başarılı + hata senaryosu.

6
Mimari Kararlar
Neden NestJS + Go? Webhook neden tercih edildi? Rate limiting algoritması hangisi, neden?

README Şablon Yapısı
Markdown
# CampusConnect

**Öğrenci:** Ad Soyad
**Okul No:** 2021XXX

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
| POST  | /api/v1/users | Kullanıcı oluştur |
| ...   | ...  | ...      |

## Örnek Kullanım
```bash
curl -X POST http://localhost:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Ali","email":"ali@mail.com","password":"123456"}'
```

## Mimari Kararlar
...
⚠ README Kontrol:
AI Agent README'yi okur ve şunları kontrol eder: Kurulum talimatlarını takip edip projeyi başarıyla çalıştırabilir mi? Endpoint listesi güncel ve doğru mu? Örnek curl komutları çalışıyor mu?
🎯 AI Agent Puanlama Rubric
GitHub'a push ettiğiniz anda AI Agent otomatik olarak repoyu kontrol eder ve aşağıdaki kriterlere göre puan verir.

Kategori	Kontrol	Puan Etkisi
Repo Yapısı	.gitignore doğru, .env yok, README tam, klasör yapısı uygun	Eksikse -0.5p ~ -1.0p
Fonksiyonel Test	Her endpoint curl ile çağrılır, beklenen status code ve response kontrolü	Görev puanından düşer
GraphQL Test	Query ve mutation çalışıyor mu, nested resolver doğru mu	Görev 3-4 puanından düşer
Webhook Flow	NestJS'te event oluştur → Go servisine bildirim geldi mi	Görev 5 puanından düşer
Güvenlik Review	Hardcoded secret var mı? SQL injection riski? .env commit'lenmiş mi?	Güvenlik ihlali: -0.5p her biri
Kod Kalitesi	Lint hataları, idiomatic patterns, tutarsız yapı	Ciddi sorunlarda -0.25p
Git Kalitesi	Anlamlı commit mesajları, düzenli commit geçmişi	Tek commit = -0.25p
Dokümantasyon	README kurulum çalışıyor mu, endpoint listesi doğru mu, Swagger aktif mi	Görev 10 puanından düşer
💡 Puanlama Akışı:
Repo push → AI Agent clone → README oku → Kurulum dene → Endpoint test → Güvenlik tarama → Kod kalite analiz → Puan raporu oluştur (10 üzerinden + bonus).



