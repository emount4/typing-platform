ARG REGISTRY=public.ecr.aws/docker/library
FROM ${REGISTRY}/golang:1.26.2-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go test ./... && go vet ./...
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM build AS race
RUN for attempt in 1 2 3; do \
      apk add --no-cache --repositories-file /dev/null --repository https://dl-2.alpinelinux.org/alpine/v3.23/main gcc musl-dev && exit 0; \
    done; exit 1
RUN CGO_ENABLED=1 go test -race ./...

FROM ${REGISTRY}/alpine:3.23
RUN addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/server ./server
USER app
EXPOSE 8090
ENTRYPOINT ["./server"]
