package main

// import (
// 	"log"
// 	"net/http"
// 	"os"
// 	"os/signal"
// 	"syscall"
// 	"time"

// 	"knight-multiplayer/config"
// 	"knight-multiplayer/handlers"
// 	"knight-multiplayer/services"
// )

// func mains() {
// 	// Initialize database connection
// 	db, err := config.InitDB()
// 	if err != nil {
// 		log.Fatal("Failed to connect to database:", err)
// 	}

// 	defer db.Close()

// 	// Initialize services
// 	playerService := services.NewPlayerService(db)

// 	// Initialize handlers
// 	apiHandler := handlers.NewAPIHandler(playerService)
// 	wsHandler := handlers.NewWebSocketHandler(playerService)

// 	// Setup routes
// 	http.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
// 		handlers.SetCORSHeaders(w)
// 		apiHandler.HandleAPI(w, r)
// 	})

// 	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
// 		handlers.SetCORSHeaders(w)
// 		wsHandler.HandleWebSocket(w, r)
// 	})

// 	// Setup CORS middleware
// 	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
// 		handlers.SetCORSHeaders(w)
// 		if r.Method == "OPTIONS" {
// 			w.WriteHeader(http.StatusOK)
// 			return
// 		}
// 		http.NotFound(w, r)
// 	})

// 	// Start cleanup routine
// 	go playerService.StartCleanupRoutine()

// 	// Start server
// 	server := &http.Server{
// 		Addr:         ":8080",
// 		ReadTimeout:  30 * time.Second,
// 		WriteTimeout: 30 * time.Second,
// 	}

// 	// Graceful shutdown
// 	go func() {
// 		sigChan := make(chan os.Signal, 1)
// 		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
// 		<-sigChan
// 		log.Println("Shutting down server...")
// 		server.Close()
// 	}()

// 	log.Println("Server starting on :8080")
// 	log.Println("WebSocket endpoint: ws://localhost:8080/ws")
// 	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
// 		log.Fatal("Server failed to start:", err)
// 	}
// }
