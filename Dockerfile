FROM golang:1.23.0 AS build

WORKDIR /marauders_map
COPY . .

RUN go mod download
RUN go build .

EXPOSE 8080

CMD ["./marauders_map"]