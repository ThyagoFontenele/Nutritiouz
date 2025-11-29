FROM golang:1.22.0

WORKDIR /api

COPY api/go.mod api/go.sum ./

RUN go mod download

COPY api/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /docker-nutritiouz

EXPOSE 8080


CMD ["/docker-nutritiouz"]