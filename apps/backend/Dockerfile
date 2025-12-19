FROM golang:1.25 AS builder
WORKDIR /src

COPY go.mod ./
#COPY go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/api ./api

EXPOSE 8080
ENTRYPOINT ["/app/api"]
