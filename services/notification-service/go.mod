module github.com/rluders/obs-tutorial/services/notification-service

go 1.23

require (
    github.com/nats-io/nats.go v1.36.0
    github.com/rluders/obs-tutorial/pkg v0.0.0
)

replace github.com/rluders/obs-tutorial/pkg => ../../pkg