FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
ARG VERSION=1.0.0
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/seedance-image-verifier .

FROM alpine:3.20
RUN addgroup -S -g 10001 verifier \
    && adduser -S -D -H -u 10001 -G verifier verifier
COPY --from=build /out/seedance-image-verifier /usr/local/bin/seedance-image-verifier
ENV LISTEN=0.0.0.0:8787
USER 10001:10001
EXPOSE 8787
ENTRYPOINT ["/usr/local/bin/seedance-image-verifier"]
