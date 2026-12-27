FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -o /sim ./cmd/sim

FROM scratch
COPY --from=build /sim /sim
ENTRYPOINT ["/sim"]
