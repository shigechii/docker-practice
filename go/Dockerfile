FROM golang:1.27.5 AS dev

WORKDIR /app

# ホットリロード用
RUN go install github.com/air-verse/air@v1.69.0

COPY go.mod go.sum ./
RUN go mod download

COPY . .

CMD ["air", "-c", ".air.toml"]
