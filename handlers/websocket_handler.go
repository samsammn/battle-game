package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"battle-game/models"
	"battle-game/services"
	"battle-game/utils"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type WebSocketHandler struct {
	playerService *services.PlayerService
	clients       map[*websocket.Conn]int
	clientsMutex  sync.RWMutex
}

type WebSocketMessage struct {
	Type       string      `json:"type"`
	Data       interface{} `json:"data,omitempty"`
	PlayerID   int         `json:"player_id,omitempty"`
	PlayerName string      `json:"player_name,omitempty"`
	Chat       string      `json:"chat,omitempty"`
}

func NewWebSocketHandler(playerService *services.PlayerService) *WebSocketHandler {
	return &WebSocketHandler{
		playerService: playerService,
		clients:       make(map[*websocket.Conn]int),
	}
}

func (h *WebSocketHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	SetCORSHeaders(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "Failed to upgrade connection")
		return
	}

	h.clientsMutex.Lock()
	h.clients[conn] = 0
	h.clientsMutex.Unlock()

	log.Println("Client connected")

	go h.readLoop(conn)
}

func (h *WebSocketHandler) StartBroadcastLoop() {
	ticker := time.NewTicker(50 * time.Millisecond)

	var lastPlayers = make(map[int]models.PlayerStatus)

	go func() {
		for range ticker.C {
			players := h.playerService.GetAllPlayers()

			change := false

			for i, player := range players {
				lastPlayer := lastPlayers[player.ID]

				lastPlayers[player.ID] = models.PlayerStatus{
					X:     player.X,
					Y:     player.Y,
					State: player.State,
				}

				if players[i].X != lastPlayer.X || players[i].Y != lastPlayer.Y || players[i].State != lastPlayer.State {
					change = true
					break
				}
			}

			if change {
				message := WebSocketMessage{
					Type: "players_update",
					Data: players,
				}

				h.clientsMutex.RLock()
				for conn := range h.clients {
					conn.WriteJSON(message)
				}
				h.clientsMutex.RUnlock()
			}
		}
	}()
}

func (h *WebSocketHandler) readLoop(conn *websocket.Conn) {
	defer func() {
		h.clientsMutex.Lock()
		delete(h.clients, conn)
		h.clientsMutex.Unlock()
		conn.Close()
		log.Println("Client disconnected")
	}()

	for {
		var msg WebSocketMessage
		if err := conn.ReadJSON(&msg); err != nil {
			log.Println("ReadJSON error:", err)
			break
		}

		switch msg.Type {
		case "join":
			log.Println("[PlayerJoin] :", msg.PlayerName)

			response, err := h.playerService.JoinGame(msg.PlayerName)
			if err != nil {
				log.Println("ErrorJoin:", err)
				continue
			}

			player := response.Player

			h.clientsMutex.Lock()
			h.clients[conn] = player.ID
			h.clientsMutex.Unlock()

			h.sendJoinToClient(*player, conn)
		case "player_update":
			// Deserialize nested map properly
			dataBytes, _ := json.Marshal(msg.Data)
			var updateReq models.UpdatePlayerRequest
			if err := json.Unmarshal(dataBytes, &updateReq); err != nil {
				log.Println("Invalid player_update data:", err)
				continue
			}

			// Gunakan PlayerID langsung karena sekarang int
			playerID := msg.PlayerID

			if _, err := h.playerService.UpdatePlayer(playerID, &updateReq); err != nil {
				log.Println("UpdatePlayer error:", err)
			}
		case "attack":
			attackerID := msg.PlayerID

			attackResponse, err := h.playerService.ProcessAttack(attackerID)
			if err != nil {
				log.Println("Attack error:", err)
			}

			h.sendAttackToClient(attackResponse, conn)
		case "leave":
			playerID := msg.PlayerID

			err := h.playerService.LeaveGame(playerID)
			if err != nil {
				log.Println("Leave error:", err)
			}

			log.Println("[PlayerLeave] :", msg.PlayerID)

			h.sendLeaveToClient(conn)

			for playerConn := range h.clients {
				h.sendPlayersToClient(playerConn)
			}
		case "changeType":
			dataBytes, _ := json.Marshal(msg.Data)
			var updateReq models.UpdatePlayerRequest
			if err := json.Unmarshal(dataBytes, &updateReq); err != nil {
				log.Println("Invalid player_update data:", err)
				continue
			}

			// Gunakan PlayerID langsung karena sekarang int
			playerID := msg.PlayerID

			if _, err := h.playerService.UpdatePlayer(playerID, &updateReq); err != nil {
				log.Println("UpdatePlayer error:", err)
			}

			for playerConn := range h.clients {
				h.sendPlayersToClient(playerConn)
			}
		case "chat":
			playerID := msg.PlayerID
			chat := msg.Chat

			player, err := h.playerService.GetPlayer(playerID)
			if err != nil {
				log.Println("Chat error:", err)
			}

			log.Println("[Chat]:", player.Name, "=>", chat)

			for playerConn, id := range h.clients {
				if playerID != id {
					h.sendChatToClient(chat, *player, playerConn)
				}
			}
		}
	}
}

func (h *WebSocketHandler) sendPlayersToClient(conn *websocket.Conn) {
	players := h.playerService.GetAllPlayers()

	message := WebSocketMessage{
		Type: "players_update",
		Data: players,
	}

	if err := conn.WriteJSON(message); err != nil {
		log.Println("WriteJSON error:", err)
	}
}

func (h *WebSocketHandler) sendJoinToClient(player models.Player, conn *websocket.Conn) {
	message := WebSocketMessage{
		Type: "join",
		Data: player,
	}

	if err := conn.WriteJSON(message); err != nil {
		log.Println("WriteJSON error:", err)
	}
}

func (h *WebSocketHandler) sendAttackToClient(attackResponse *models.AttackResponse, conn *websocket.Conn) {
	message := WebSocketMessage{
		Type: "attack",
		Data: attackResponse,
	}

	if err := conn.WriteJSON(message); err != nil {
		log.Println("WriteJSON error:", err)
	}
}

func (h *WebSocketHandler) sendLeaveToClient(conn *websocket.Conn) {
	message := WebSocketMessage{
		Type: "leave",
	}

	if err := conn.WriteJSON(message); err != nil {
		log.Println("WriteJSON error:", err)
	}
}

func (h *WebSocketHandler) sendChatToClient(chat string, player models.Player, conn *websocket.Conn) {
	message := WebSocketMessage{
		Type: "chat",
		Data: player,
		Chat: chat,
	}

	if err := conn.WriteJSON(message); err != nil {
		log.Println("WriteJSON error:", err)
	}
}
