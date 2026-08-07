# ---- dev stage: hot-reload with air ----
FROM golang:1.26.5-alpine3.24 AS dev

WORKDIR /app
RUN go install github.com/air-verse/air@latest
COPY go.mod go.sum ./
RUN go mod download

EXPOSE 9000
CMD ["air", "-c", ".air.toml"]

# ---- build stage: compile a static binary ----
FROM golang:1.26.5-alpine3.24 AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o go-container ./app

# ---- runtime stage: just the binary + assets, no Go toolchain ----
FROM alpine:3.24

RUN apk add --no-cache dmidecode

WORKDIR /app
COPY --from=build /app/go-container .

EXPOSE 9000

CMD ["./go-container"]
