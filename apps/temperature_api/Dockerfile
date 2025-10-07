FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

COPY . ./
RUN CGO_ENABLED=0 GOOS=linux go build -o temperature

FROM scratch

COPY --from=builder /app/temperature .
EXPOSE 8081
CMD ["/temperature"]