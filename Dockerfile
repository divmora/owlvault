# Build the server binary
FROM golang:1.27-alpine AS build-owlvault

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /go/bin/owlvault ./cmd/owlvault

# Runtime image
FROM alpine:3.25

ENV OWLVAULT_CONFIG_PATH=/config/owlvault-config.yaml

RUN mkdir /config
COPY --from=build-owlvault /go/bin/owlvault /bin/owlvault
COPY config.yaml /config/owlvault-config.yaml

EXPOSE 8080

ENTRYPOINT ["/bin/owlvault"]
