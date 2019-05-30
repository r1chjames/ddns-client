FROM golang:1.11

LABEL maintainer="Richard James<richjames11@gmail.com>"

COPY . .
RUN make build

# Run the executable
CMD ["go run main.go"]