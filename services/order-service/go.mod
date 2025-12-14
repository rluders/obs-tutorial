module github.com/rluders/obs-tutorial/services/order-service

go 1.23

require (
    github.com/go-chi/chi/v5 v5.0.12
	github.com/nil-go/konf v0.6.0
    github.com/rluders/obs-tutorial/pkg v0.0.0
)

replace github.com/rluders/obs-tutorial/pkg => ../../pkg
