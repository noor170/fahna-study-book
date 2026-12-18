package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"
)

//go:embed oop_360_ebook.html sql_360_learning_guide.html java_python_ds_360_ebook.html
var staticFiles embed.FS

const indexFile = "oop_360_ebook.html"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("listen on port %s: %w", port, err)
	}

	server := &http.Server{
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("serving on :%s", port)
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server stopped unexpectedly: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	shutdownErr := server.Shutdown(shutdownContext)
	if shutdownErr != nil {
		closeErr := server.Close()
		serveErr := <-serverErrors
		return errors.Join(
			fmt.Errorf("graceful shutdown failed: %w", shutdownErr),
			closeErr,
			unexpectedServeError(serveErr),
		)
	}

	if err := <-serverErrors; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("HTTP server stopped unexpectedly: %w", err)
	}
	return nil
}

func unexpectedServeError(err error) error {
	if err == nil || errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return fmt.Errorf("HTTP server stopped unexpectedly: %w", err)
}

func newHandler() http.Handler {
	fileServer := http.FileServer(http.FS(staticFiles))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok\n"))
			return
		}

		requestedFile := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if requestedFile != "" && fs.ValidPath(requestedFile) {
			info, err := fs.Stat(staticFiles, requestedFile)
			switch {
			case err == nil && !info.IsDir():
				fileServer.ServeHTTP(w, r)
				return
			case err != nil && !errors.Is(err, fs.ErrNotExist):
				http.Error(w, "unable to read static file", http.StatusInternalServerError)
				return
			}
		}

		indexRequest := r.Clone(r.Context())
		indexRequest.URL.Path = "/" + indexFile
		fileServer.ServeHTTP(w, indexRequest)
	})
}
