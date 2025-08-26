const WS_URL = "ws://localhost:8000/ws"
// const WS_URL = "wss://samsam.my.id/ws"

let websocket = null // Ganti EventSource dengan WebSocket

// Game State
let currentPlayer = null
let animationID = null
let allPlayers = {}
let gameStarted = false

// UI Elements
const loginScreen = document.getElementById("loginScreen")
const gameScreen = document.getElementById("gameScreen")
const playerNameInput = document.getElementById("playerName")
const joinButton = document.getElementById("joinButton")
const leaveButton = document.getElementById("leaveButton")
const loginError = document.getElementById("loginError")
const currentPlayerNameSpan = document.getElementById("currentPlayerName")
const playersCountSpan = document.getElementById("playersCount")
const chatInput = document.getElementById("chat-input")

// mobile button
const controls = document.getElementById("mobileControls")
const actions = document.getElementById("mobileActions")

let btnMobileLeftOn = false
let btnMobileRightOn = false


/* ====== WEBSOCKET CONNECTION ====== */
function startWebSocketConnection(onOpenCallback) {
  if (websocket && websocket.readyState === WebSocket.OPEN) {
    console.log("[v0] WebSocket already connected, skip new connection")
    return
  }

  websocket = new WebSocket(WS_URL)

  websocket.onopen = () => {
    if (onOpenCallback) {
      onOpenCallback()
    }

    console.log("[v0] WebSocket connection opened")

    if (currentPlayer) {
      websocket.send(
        JSON.stringify({
          type: "join",
          player_name: currentPlayer.name,
        }),
      )
    }
  }

  websocket.onmessage = (event) => {
    try {
      const data = JSON.parse(event.data)

      switch (data.type) {
        case "join": 
          currentPlayer = new Player(data.data)
          allPlayers[currentPlayer.id] = currentPlayer

          currentPlayerNameSpan.textContent = currentPlayer.name
          loginScreen.style.display = "none"
          gameScreen.style.display = "block"
          gameStarted = true

          if (!animationID) {
            animationID = requestAnimationFrame(gameLoop)
          }

          break
        case "players_update":
          updatePlayersFromWebSocket(data.data)
          break
        case "attack":
          if (data.data.success && data.data.hit_count > 0) {
            console.log(`[v0] Attack hit ${data.data.hit_count} player(s)`)
            showAttackEffect()
          }
          break
        case "leave":
          gameStarted = false
          currentPlayer = null
          allPlayers = {}

          loginScreen.style.display = "flex"
          gameScreen.style.display = "none"
          playerNameInput.value = ""

          stopWebSocketConnection()
          break
        case "chat":
          let player = new Player(data.data)
          player.chatText = data.chat
          player.chatTime = Date.now()
          player.targetX = player.x
          player.targetY = player.y

          allPlayers[player.id] = player
          break
        case "afk_disconnect":
          if (data.last_update > 0) {
            gameStarted = false
            currentPlayer = null
            allPlayers = {}

            stopWebSocketConnection()

            loginScreen.style.display = "flex"
            gameScreen.style.display = "none"
            playerNameInput.value = ""
          }
          break
        default:
          console.log("[v0] Unknown message type:", data.type)
      }
    } catch (error) {
      console.error("[v0] WebSocket message parse error:", error)
    }
  }

  websocket.onerror = (error) => {
    console.error("[v0] WebSocket connection error:", error)
  }

  websocket.onclose = (event) => {
    console.log("[v0] WebSocket connection closed:", event.code, event.reason)
    websocket = null

    // Reconnect jika game masih berjalan
    if (gameStarted && currentPlayer) {
      setTimeout(() => {
        startWebSocketConnection()
      }, 2000)
    }
  }
}

function stopWebSocketConnection() {
  if (websocket) {
    console.log("[v0] WebSocket connection stopped")
    websocket.close()
    websocket = null
  }
}

async function sendUpdatePlayerData(playerData) {
  if (websocket && websocket.readyState === WebSocket.OPEN) {
    websocket.send(
      JSON.stringify({
        type: "player_update",
        data: playerData,
        player_id: playerData.id,
      }),
    )
  }
}
async function sendChangeType(playerData) {
  if (websocket && websocket.readyState === WebSocket.OPEN) {
    websocket.send(
      JSON.stringify({
        type: "changeType",
        data: playerData,
        player_id: playerData.id,
      }),
    )
  }
}

async function sendGetPlayersData() {
  if (websocket && websocket.readyState === WebSocket.OPEN) {
    websocket.send(
      JSON.stringify({
        type: "get_players",
      }),
    )
  }
}

async function sendJoinGame(playerName) {
  if (websocket && websocket.readyState === WebSocket.OPEN) {
    websocket.send(
      JSON.stringify({
        type: "join",
        player_name: playerName,
      }),
    )
  }
}

async function sendAttack(playerID) {
    if (websocket && websocket.readyState === WebSocket.OPEN) {
      websocket.send(
        JSON.stringify({
          type: "attack",
          player_id: playerID,
        }),
      )
    }
}

async function sendLeaveGame() {
  if (websocket && websocket.readyState === WebSocket.OPEN) {
    websocket.send(
      JSON.stringify({
        type: "leave",
        player_id: currentPlayer.id,
      }),
    )
    
    controls.style.display = "none";
    actions.style.display = "none";
  }
}

async function sendChat(text) {
  if (websocket && websocket.readyState === WebSocket.OPEN) {
    websocket.send(
      JSON.stringify({
        type: "chat",
        chat: text,
        player_id: currentPlayer.id,
      }),
    )
  }
}