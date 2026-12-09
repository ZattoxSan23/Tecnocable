FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/tecnocable-go-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/tecnocable-go-migrate ./cmd/migrate
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/tecnocable-go-media-analyzer ./cmd/media-analyzer

FROM alpine:3.23
RUN addgroup -S tecnocable && adduser -S tecnocable -G tecnocable
RUN apk add --no-cache ffmpeg chromaprint tzdata
WORKDIR /app
COPY --from=build /out/tecnocable-go-api /usr/local/bin/tecnocable-go-api
COPY --from=build /out/tecnocable-go-migrate /usr/local/bin/tecnocable-go-migrate
COPY --from=build /out/tecnocable-go-media-analyzer /usr/local/bin/tecnocable-go-media-analyzer
COPY migrations ./migrations
USER tecnocable
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/tecnocable-go-api"]
