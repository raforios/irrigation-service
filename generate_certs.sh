# 1. Generar certificados SSL autofirmados
mkdir -p deploy/certs
openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout deploy/certs/server.key -out deploy/certs/server.crt \
  -subj "/CN=localhost"

# 2. Levantar el entorno
docker-compose up --build