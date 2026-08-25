FROM golang:1.23-alpine AS build
WORKDIR /src
ENV GOPROXY=off GOSUMDB=off CGO_ENABLED=0
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
RUN go build -mod=vendor -o /out/medgas ./cmd/medgas

FROM golang:1.23-alpine
WORKDIR /app
ENV GOPROXY=off GOSUMDB=off MEDGAS_DATA_DIR=/app/data MEDGAS_ADDR=:8080
COPY --from=build /out/medgas /usr/local/bin/medgas
EXPOSE 8080
CMD ["medgas"]
