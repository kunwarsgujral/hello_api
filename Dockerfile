FROM docker.io/library/golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /hello_api .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /hello_api /hello_api
EXPOSE 8080 9090
ENTRYPOINT ["/hello_api"]
