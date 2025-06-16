FROM golang:1.22

WORKDIR /app

# Copy the entire project
COPY . .

RUN go mod download

# Build the Go app
RUN go build -o entain .

EXPOSE 8080

# Start the application
CMD ["/app/entain"]



