# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM node:24-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS app
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
ARG TARGETOS TARGETARCH VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /out/verbrauchstracker ./cmd/verbrauchstracker \
    && mkdir /out/data

# No RUN below this line, so that images for other architectures need no emulation.
FROM alpine:3.24
COPY --from=app /out/verbrauchstracker /usr/local/bin/
COPY --from=app --chown=10001:10001 /out/data /data
COPY LICENSE THIRD_PARTY_LICENSES.txt /usr/share/licenses/verbrauchstracker/
ENV DATA_DIR=/data LISTEN_ADDR=:8080
USER 10001:10001
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=40s CMD ["verbrauchstracker", "healthcheck"]
ENTRYPOINT ["verbrauchstracker"]
