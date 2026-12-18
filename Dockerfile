FROM golang:1.27-alpine3.25 as builder

ENV MINIMA_BIN /usr/local/bin/minima

WORKDIR /src

COPY go.mod go.sum main.go ./

RUN go mod download && \
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $MINIMA_BIN .

FROM gcr.io/distroless/static-debian13 as final

COPY --from=builder /usr/local/bin/minima /usr/local/bin/minima

ENTRYPOINT ["/usr/local/bin/minima"]