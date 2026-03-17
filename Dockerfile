FROM golang:1.25.1

# Use an absolute working directory to avoid warnings and unexpected behavior
WORKDIR /app

# Copy only module files first to leverage Docker layer caching
COPY api/go.mod api/go.sum ./
RUN go mod download

# Copy application source (only the api folder)
COPY api/ ./

# Remove any .env that may exist in the build context (do not bake secrets into the image)
RUN rm -f .env

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /docker-nutritiouz

EXPOSE 8080

CMD ["/docker-nutritiouz"]
