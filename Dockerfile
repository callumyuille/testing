FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /out/urlshort ./cmd/server

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/urlshort /urlshort
EXPOSE 8080
ENTRYPOINT ["/urlshort"]
