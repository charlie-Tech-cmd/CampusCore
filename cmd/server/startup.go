package main

import (
	"errors"
	"log"
	"net/http"
)

// startServer starts the HTTP server and reports unexpected listener errors.
func startServer(server *http.Server, tlsCertFile, tlsKeyFile string) <-chan error {
	serverErrors := make(chan error, 1)

	go func() {
		if (tlsCertFile == "") != (tlsKeyFile == "") {
			serverErrors <- errors.New("both TLS certificate and key files must be configured")
			return
		}
		log.Printf("Server listening on %s", server.Addr)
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
