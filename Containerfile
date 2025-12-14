FROM golang:1.23 AS builder

# Which service are we building?
ARG SERVICE_NAME

WORKDIR /app

# Workspace + shared packages
COPY go.work ./go.work
COPY pkg ./pkg

# Copy only the selected service
COPY services/${SERVICE_NAME} ./services/${SERVICE_NAME}

WORKDIR /app/services/${SERVICE_NAME}

# Build the binary from cmd/
RUN go build -o ${SERVICE_NAME} ./cmd/main.go

FROM gcr.io/distroless/base-debian12

WORKDIR /app

COPY --from=builder /app/services/${SERVICE_NAME}/${SERVICE_NAME} .

ENTRYPOINT ["./${SERVICE_NAME}"]
