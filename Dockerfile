# One image for hosting: the API, the promo page, the admin console build and the admin-account tool.
#   docker build -t outsy . && docker run -p 8080:8080 -e DATABASE_URL=... -e API_BASE_URL=... outsy

FROM node:24-alpine AS console
WORKDIR /console
COPY console/package.json console/package-lock.json ./
# The console pins i18next 25 while react-i18next 17 asks for 26: same install as on the Mac.
RUN npm ci --legacy-peer-deps
COPY console/ ./
# Same address as the API, and relative asset links, so the console works under any CONSOLE_PATH.
RUN VITE_API_URL=/api npm run build -- --base=./

FROM golang:1.25-alpine AS server
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -o /out/outsy ./cmd/outsy && CGO_ENABLED=0 go build -o /out/admin ./cmd/admin

FROM alpine:3.22
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=server /out/ ./
COPY --from=console /console/dist ./console
COPY server/files/app_images ./app_images
COPY promo ./promo
ENV APP_ENV=production \
    CONSOLE_DIR=/app/console \
    PROMO_DIR=/app/promo \
    FILES_DIR=/data/files \
    MAPS_DIR=/data/maps
# /data is the persistent disk: the images the app shows are copied onto it on every start.
# On Render the public address comes from RENDER_EXTERNAL_URL unless API_BASE_URL is set.
CMD ["sh", "-c", "mkdir -p $FILES_DIR/app_images && cp /app/app_images/* $FILES_DIR/app_images/ && API_BASE_URL=${API_BASE_URL:-$RENDER_EXTERNAL_URL} exec /app/outsy"]
