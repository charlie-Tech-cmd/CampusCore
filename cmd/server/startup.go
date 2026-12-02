package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
)

func configureLogging(environment string) {
	var handler slog.Handler
	if strings.EqualFold(environment, "production") {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		handler = slog.NewTextHandler(os.Stdout, nil)
	}
	slog.SetDefault(slog.New(handler))
}

// startServer starts the HTTP server and reports unexpected listener errors.
func startServer(server *http.Server, tlsCertFile, tlsKeyFile string) <-chan error {
	serverErrors := make(chan error, 1)

	go func() {
		if (tlsCertFile == "") != (tlsKeyFile == "") {
			serverErrors <- errors.New("both TLS certificate and key files must be configured")
			return
		}
		slog.Info("HTTP server listening", "address", server.Addr)
		var err error
		if tlsCertFile != "" {
			err = server.ListenAndServeTLS(tlsCertFile, tlsKeyFile)
		} else {
			err = server.ListenAndServe()
		}
		if err != nil && err != http.ErrServerClosed {
			serverErrors <- err
		}
	}()

	return serverErrors
}
