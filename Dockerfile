FROM golang:1.11

LABEL maintainer="Richard James<richjames11@gmail.com>"

COPY . .
RUN go get -d -v ./...
RUN go install -v ./...
RUN go build main.go

# Run the executable
CMD ["go run main.go"]