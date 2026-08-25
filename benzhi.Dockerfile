FROM golang:1.23
WORKDIR /app
ENV GOPROXY=off GOSUMDB=off MEDGAS_DATA_DIR=/app/data MEDGAS_ADDR=:8080
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
RUN go build -mod=vendor -o /usr/local/bin/medgas ./cmd/medgas
EXPOSE 8080
CMD ["medgas"]
