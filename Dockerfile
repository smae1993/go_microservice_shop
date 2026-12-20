FROM golang:1.23-alpine AS prepared
WORKDIR /src
RUN apk add --no-cache protobuf git ca-certificates
RUN GOBIN=/usr/local/bin go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.35.1 &&     GOBIN=/usr/local/bin go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
COPY go.mod ./
RUN go mod download
COPY . .
RUN protoc -I contracts/proto --go_out=. --go_opt=module=shop --go-grpc_out=. --go-grpc_opt=module=shop contracts/proto/catalog.proto && go mod tidy

FROM prepared AS test
RUN go test ./... && go vet ./...

FROM prepared AS build
ARG TARGET
RUN CGO_ENABLED=0 go build -trimpath -o /out/server ./${TARGET}/cmd/server

FROM alpine:3.21 AS runtime
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
COPY --from=build /out/server /usr/local/bin/server
USER app
EXPOSE 8080 9090
ENTRYPOINT ["/usr/local/bin/server"]
