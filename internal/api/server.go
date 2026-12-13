package api

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

type Server struct {
	router  *gin.Engine
	handler *Handler
}

func NewServer() *Server {

	// Create a Gin router with default middleware (logger and recovery)
	engine := gin.Default()
	handler := NewHandler(engine)

	server := &Server{
		router:  engine,
		handler: handler,
	}
	return server
}

func (s *Server) Start(port int, host string) error {

	httpServer := &http.Server{
		Addr:    host + ":" + strconv.Itoa(port),
		Handler: s.router.Handler(),
	}

	go func() {
		// service connections
		log.Printf("Starting gocast listening at %s:%d  ", host, port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error starting gocast: %s\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with
	// a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	// kill (no params) by default sends syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall.SIGKILL but can't be caught, so don't need add it
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down gocast server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %s", err)
	}

	log.Println("Server exiting")
	return nil
}
