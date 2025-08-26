package main

import (
	"battle-game/handlers"
	"battle-game/services"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var MAINTENANCE = false

func assetsHandler() http.Handler {
	fs := http.FileServer(http.Dir("assets"))
	return http.StripPrefix("/assets/", fs)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	var tmpl *template.Template

	var mt = r.URL.Query().Get("maintenance")
	if mt != "" {
		MAINTENANCE = true
	}

	if MAINTENANCE {
		tmpl = template.Must(template.ParseFiles("assets/maintenance.html"))
	} else {
		tmpl = template.Must(template.ParseFiles("assets/index.html"))
	}

	err := tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func main() {
	// db, err := config.InitDB()
	// if err != nil {
	// 	log.Fatal("Failed to connect to database:", err)
	// }

	// defer db.Close()

	playerService := services.NewPlayerService()
	wsHandler := handlers.NewWebSocketHandler(playerService)

	http.Handle("/assets/", assetsHandler())
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/ws", wsHandler.HandleWebSocket)

	// go playerService.StartCleanupRoutine()
	go wsHandler.StartBroadcastLoop()

	// Start server
	server := &http.Server{
		Addr:         ":8000",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down server...")
		server.Close()
	}()

	fmt.Println("Server running on port 8000")

	err := server.ListenAndServe()
	if err != nil {
		log.Fatal("Error run server:", err)
	}
}
