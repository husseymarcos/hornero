# syntax=docker/dockerfile:1

# --- Frontend: assets de Inertia (public/build) -------------------------------
FROM --platform=$BUILDPLATFORM node:24-bookworm-slim AS frontend
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources/css ./resources/css
COPY resources/js ./resources/js
COPY public ./public
RUN npm run build

# --- Backend: un solo binario Go ----------------------------------------------
FROM --platform=$BUILDPLATFORM golang:1.27-bookworm AS build
ARG TARGETOS=linux
ARG TARGETARCH=amd64
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
# Vistas embebidas, migraciones, comandos y el resto del código Go.
COPY . .
# SQLite es modernc.org/sqlite (Go puro), así que no hace falta CGO y se puede
# compilar cruzado para amd64 aunque el runner sea arm64.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/app . && \
    rm -rf /root/.cache/go-build

# --- Runtime ------------------------------------------------------------------
FROM debian:bookworm-slim

# Certificados para HTTPS (DolarApi, push) y base de zonas horarias.
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/* /var/cache/apt/archives/* \
    && ln -snf /usr/share/zoneinfo/America/Argentina/Buenos_Aires /etc/localtime \
    && echo America/Argentina/Buenos_Aires > /etc/timezone \
    && groupadd --system --gid 1000 hornero \
    && useradd --uid 1000 --gid 1000 --create-home --shell /bin/sh hornero

ENV TZ=America/Argentina/Buenos_Aires \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000

WORKDIR /app
COPY --from=build /out/app ./app
COPY --from=frontend /app/public ./public
COPY docker-entrypoint.sh ./docker-entrypoint.sh

# El volumen de Kamal se monta en /app/storage. Crear los directorios acá deja
# que el primer montaje herede el dueño hornero y no root.
RUN chmod +x ./docker-entrypoint.sh \
    && mkdir -p storage/app/private storage/app/public storage/framework/sessions storage/logs \
    && chown -R hornero:hornero /app

USER hornero
EXPOSE 8000
ENTRYPOINT ["./docker-entrypoint.sh"]
CMD ["./app"]
