FROM golang:1.25-alpine
WORKDIR /the/workdir/path
COPY go.mod go.sum ./
RUN go mod download
CMD ["docker", "run", "."]
EXPOSE 8080