FROM golang:1.25.1
WORKDIR ./api
COPY ./api/go.mod ./api/go.sum ./
RUN go mod tidy
COPY ./api .
RUN rm -f .env
RUN CGO_ENABLED=0 GOOS=linux go build -o /docker-nutritiouz

EXPOSE 8080

CMD ["/docker-nutritiouz"]
