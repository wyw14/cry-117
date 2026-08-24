FROM golang:1.26.2
WORKDIR /app
ENV GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
RUN go build -mod=vendor -o /usr/local/bin/cableride ./cmd/cableride
CMD ["/usr/local/bin/cableride", "-addr", "0.0.0.0:21217", "-data", "/var/lib/cableride"]
