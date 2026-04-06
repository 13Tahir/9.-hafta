FROM node:18-alpine

WORKDIR /app

# Bagimliliklari yukle
RUN apk add --no-cache openssl
COPY package*.json ./
RUN npm install

# Kaynak kodu kopyala
COPY . .

# Prisma client olustur
RUN npx prisma generate || true

# Build
RUN npm run build

# Baslat (migration + start)
CMD ["sh", "-c", "npx prisma migrate dev --name init && npx prisma migrate deploy && node dist/main.js"]
