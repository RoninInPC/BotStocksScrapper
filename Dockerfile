FROM golang:1.27.1 AS builder
WORKDIR /bin
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /bin/bot ./cmd/main.go

FROM scratch

RUN apt-get update && apt-get install -y tzdata
ENV TZ="Europe/Moscow"
COPY config.yaml /config/
COPY --from=builder /bin/bot /bot

CMD ["/bot"]