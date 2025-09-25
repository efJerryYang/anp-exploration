FROM golang:1.24 AS build
WORKDIR /src

COPY . .

ARG TARGETOS=linux
ARG TARGETARCH=amd64
ENV CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH}

RUN go build -ldflags "-s -w" -o /out/website .
# RUN go build -o /out/website .

FROM gcr.io/distroless/static
COPY --from=build /out/website /website
EXPOSE 8080
ENTRYPOINT ["/website"]

