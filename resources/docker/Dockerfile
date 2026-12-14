FROM golang:1.24 AS build

WORKDIR /go/src/github.com/DIMO-Network/meta-transaction-processor/
COPY . /go/src/github.com/DIMO-Network/meta-transaction-processor/

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOFLAGS=-mod=vendor

RUN ls
RUN go mod tidy
RUN go mod vendor
RUN make install

FROM gcr.io/distroless/static-debian13:nonroot AS package

LABEL maintainer="DIMO <hello@dimo.zone>"

WORKDIR /

COPY --from=build /go/src/github.com/DIMO-Network/meta-transaction-processor/target/bin/meta-transaction-processor .
COPY --from=build /go/src/github.com/DIMO-Network/meta-transaction-processor/migrations ./migrations

USER nonroot:nonroot

EXPOSE 8080
EXPOSE 8888

CMD ["/meta-transaction-processor"]