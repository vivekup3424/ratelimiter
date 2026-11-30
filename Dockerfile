FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /ratelimiter .

FROM alpine:3.22
COPY --from=build /ratelimiter /ratelimiter
EXPOSE 8080
ENTRYPOINT ["/ratelimiter"]
