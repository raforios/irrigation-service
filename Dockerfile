# ===========================
# Stage 1: Build
# ===========================
FROM golang:1.23-alpine AS builder

# Instalamos git por si alguna dependencia lo requiere
RUN apk add --no-cache git

# Establecemos el directorio de trabajo
WORKDIR /app

# Copiamos archivos de dependencias primero (para aprovechar caché de Docker layers)
COPY go.mod go.sum ./
RUN go mod download

# Copiamos el código fuente
COPY . .

# Compilamos el binario
# CGO_ENABLED=0 asegura un binario estático sin dependencias de librerías C del sistema
RUN CGO_ENABLED=0 GOOS=linux go build -o irrigation-api ./cmd/server/main.go

# ===========================
# Stage 2: Run
# ===========================
FROM alpine:latest

WORKDIR /root/

# Copiamos solo el binario compilado desde el Stage 1
COPY --from=builder /app/irrigation-api .

# Exponemos el puerto interno (Nginx se conectará aquí)
EXPOSE 8080

# Comando de ejecución
CMD ["./irrigation-api"]