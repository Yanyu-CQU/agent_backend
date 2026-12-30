package main

import (
	"context"
	"net/http"
	"os"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

// echo returns the request body unchanged, including whitespace and empty bodies.
func echo(ctx context.Context, c *app.RequestContext) {
	body := c.Request.Body()
	// Log the size without recording the caller's input.
	hlog.CtxInfof(ctx, "POST /echo bytes=%d", len(body))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", body)
}

// main starts the Hertz HTTP service; ADDR overrides the local development address.
func main() {
	address := os.Getenv("ADDR")
	if address == "" {
		// Bind to loopback by default for local development.
		address = "127.0.0.1:8080"
	}
	hlog.Infof("starting echo service at %s", address)
	h := server.Default(server.WithHostPorts(address))
	h.POST("/echo", echo)
	h.Spin()
}
