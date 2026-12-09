# Stage 1: Build static Go binary
FROM golang:1.24-alpine AS go-builder

WORKDIR /src

RUN apk add --no-cache ca-certificates tzdata

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/mockguise ./cmd/mockguise

# Stage 2: Minimal FROM scratch runtime
FROM scratch

COPY --from=go-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=go-builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=go-builder /out/mockguise /mockguise

EXPOSE 8080

ENTRYPOINT ["/mockguise"]
CMD ["serve"]
