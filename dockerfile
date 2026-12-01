FROM golang:1.27.1 AS builder

WORKDIR /app

COPY go.mod   ./

RUN go mod download

COPY . . 

RUN CGO_ENABLED=0 go build -o goproxy ./cmd/proxy

#runtime stage - multi stage final image 

FROM scratch

WORKDIR /app

COPY --from=builder /app/goproxy .

EXPOSE 8080

ENTRYPOINT [ "./goproxy" ]