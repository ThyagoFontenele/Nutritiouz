FROM golang:1.25.1

# Use an absolute working directory
WORKDIR /app

# Copy module files and download dependencies (layer caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy application source
COPY . ./

# Remove any .env file from build context to avoid baking secrets
RUN rm -f .env

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /docker-nutritiouz

EXPOSE 8080

CMD ["/docker-nutritiouz"]
