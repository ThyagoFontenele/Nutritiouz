FROM golang:1.22.0

WORKDIR /api

# Copia go.mod e go.sum
COPY api/go.mod api/go.sum ./

RUN go mod download

# Copia todo o código, exceto .env
COPY api/ ./
# Remove .env se existir (garante que não vai para produção)
RUN rm -f .env

RUN CGO_ENABLED=0 GOOS=linux go build -o /docker-nutritiouz

EXPOSE 8080

CMD ["/docker-nutritiouz"]