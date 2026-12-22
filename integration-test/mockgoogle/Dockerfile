# The stand-in for Google of the integration tests (see main.go)
FROM golang:1.26.2 AS builder
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -trimpath -o /mockgoogle .

FROM scratch
COPY --from=builder /mockgoogle /mockgoogle
EXPOSE 9000
ENTRYPOINT ["/mockgoogle"]
