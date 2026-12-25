# syntax=docker/dockerfile:1

FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/burstyrouter ./cmd/burstyrouter

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/burstyrouter /burstyrouter
# A container's port is reached from outside it, so a token is required:
#   docker run -e BURSTY_TOKEN=... -p 8383:8383 \
#     -e BURSTY_LOCAL_URL=http://host.docker.internal:11434 burstyrouter
# On Linux, see "Docker" in AllRouter's guide.
ENV BURSTY_LISTEN=:8383
USER nonroot:nonroot
EXPOSE 8383
ENTRYPOINT ["/burstyrouter"]
