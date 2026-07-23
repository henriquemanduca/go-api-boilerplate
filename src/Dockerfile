FROM golang:1.22-bookworm AS builder

WORKDIR /app

COPY go.* ./
ENV CGO_ENABLED=0
RUN go env -w GO111MODULE=on
RUN go mod download

COPY . ./

RUN go build -v -o server ./cmd/main.go && \
    go build -v -o migrate ./cmd/migrate && \
    go build -v -o seed ./cmd/seed

FROM debian:bookworm-slim

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /app/server /app/server
COPY --from=builder /app/migrate /app/migrate
COPY --from=builder /app/seed /app/seed
COPY --from=builder /app/config/config-docker.yml /app/config/config-docker.yml
COPY --from=builder /app/docs /app/docs

ENV APP_ENV=docker
ENV PORT=${Port}

CMD [ "/app/server" ]
