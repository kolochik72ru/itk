FROM golang:1.24-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /itk/cmd/api/api ./cmd/api

FROM alpine:3.19
RUN apk add --no-cache ca-certificates

WORKDIR /itk
COPY --from=builder /itk/cmd/api/api /itk/api
EXPOSE 8080

ENTRYPOINT ["/itk/api"]
