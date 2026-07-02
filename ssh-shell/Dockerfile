FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

ENV GONOSUMCHECK=* GONOSUMDB=*
ENV GOFLAGS=-mod=mod

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /build/ssh-portfolio .

FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

COPY --from=builder /build/ssh-portfolio /ssh-portfolio

EXPOSE 2222

VOLUME ["/data"]

ENTRYPOINT ["/ssh-portfolio"]
CMD ["2222"]
