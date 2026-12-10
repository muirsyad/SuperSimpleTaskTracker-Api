FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /out/rest .

FROM alpine:3.20
RUN adduser -D app
USER app
COPY --from=build /out/rest /usr/local/bin/rest
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/rest"]
