FROM golang:1.24 AS build
WORKDIR /src

COPY . .

ARG TARGETOS=linux
ARG TARGETARCH=amd64
ENV CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH}
RUN go build -ldflags "-s -w -X main.GitCommit=${GIT_COMMIT:-dev} -X main.BuildTime=${BUILD_TIME:-dev} -X main.Version=${VERSION:-0.1.0}" -o /out/api .
# RUN go build -o /out/api .

FROM gcr.io/distroless/static
COPY --from=build /out/api /api
EXPOSE 8081
ENTRYPOINT ["/api"]

