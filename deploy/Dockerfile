FROM --platform=$BUILDPLATFORM docker.io/library/node:24-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
# The key is public and the same everywhere; the host comes from the page's own address.
RUN VITE_REVERB_APP_KEY=pauta npm run build

FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27-alpine AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags='-s -w' -o /pauta .

FROM docker.io/library/alpine:3
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 1000 pauta \
    && install -d -o pauta /srv/storage/app/private /srv/storage/framework/sessions /srv/storage/logs
WORKDIR /srv
COPY --from=binary /pauta ./app
COPY public/email-logo.png public/favicon.svg public/
COPY --from=assets /src/public/build public/build
# The pauta script takes the files of the same version from here.
COPY deploy/compose.yml deploy/Caddyfile deploy/pauta deploy/
ARG VERSION=dev
RUN echo "$VERSION" > deploy/VERSION && chmod -R a+rX deploy
ENV APP_ENV=production APP_DEBUG=false LOG_CHANNEL=stderr SERVER_HOST=0.0.0.0 SERVER_PORT=8000
USER pauta
EXPOSE 8000
CMD ["./app"]
