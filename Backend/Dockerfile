FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/depa . && \
    CGO_ENABLED=0 go build -trimpath -o /out/education-provider ./cmd/education-provider

FROM alpine:3.23 AS runtime
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 depa
RUN mkdir -p /var/depa/mail && chown depa /var/depa/mail && chmod 0700 /var/depa/mail
USER depa

FROM runtime AS provider
COPY --from=build /out/education-provider /usr/local/bin/education-provider
EXPOSE 18081
ENTRYPOINT ["education-provider"]

FROM runtime AS api
COPY --from=build /out/depa /usr/local/bin/depa
EXPOSE 8080
ENTRYPOINT ["depa"]
