// Canvas and Context
const canvas = document.getElementById("gameCanvas")
const ctx = canvas.getContext("2d")

function updatePlayersFromWebSocket(players) {
  const newPlayers = {}

  players?.forEach((playerData) => {
    if (allPlayers[playerData.id]) {
      allPlayers[playerData.id].updateFromServer(playerData)
      newPlayers[playerData.id] = allPlayers[playerData.id]
    } else {
      // Create new player
      const newPlayer = new Player(playerData)
      newPlayer.updateFromServer(playerData)
      newPlayers[playerData.id] = newPlayer
    }
  })

  allPlayers = newPlayers
  playersCountSpan.textContent = `Players Online: ${Object.keys(allPlayers).length}`
}

/* ====== UTIL FUNCTIONS ====== */
function loadImage(src) {
  return new Promise((resolve, reject) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = (e) => reject(new Error(`Failed to load: ${src}`))
    img.src = src
  })
}

function showError(message) {
  loginError.textContent = message
  setTimeout(() => {
    loginError.textContent = ""
  }, 5000)
}

/* ====== SPRITE DEFINITIONS ====== */
const ASSETS = [
  { name: "idle", type: {
      adult: { src: "assets/knight-adult/Knight_1/Idle.png", frames: 4, fw: 67, scale: 1.3 },
      adult2: { src: "assets/knight-adult/Knight_2/Idle.png", frames: 4, fw: 67, scale: 1.3 },
      adult3: { src: "assets/knight-adult/Knight_3/Idle.png", frames: 4, fw: 67, scale: 1.3 },
      young: { src: "assets/knights/IDLE.png", frames: 7, fw: 96, scale: 2 } 
    } 
  },
  { name: "walk", type: {
      adult: { src: "assets/knight-adult/Knight_1/Walk.png", frames: 3, fw: 74.9, scale: 1.3 },
      adult2: { src: "assets/knight-adult/Knight_2/Walk.png", frames: 3, fw: 74.9, scale: 1.3 },
      adult3: { src: "assets/knight-adult/Knight_3/Walk.png", frames: 3, fw: 74.9, scale: 1.3 },
      young: { src: "assets/knights/WALK.png", frames: 8, fw: 96, scale: 2 } 
    } 
  },
  { name: "run", type: {
      adult: { src: "assets/knight-adult/Knight_1/Run.png", frames: 7, fw: 72, scale: 1.3 },
      adult2: { src: "assets/knight-adult/Knight_2/Run.png", frames: 7, fw: 72, scale: 1.3 },
      adult3: { src: "assets/knight-adult/Knight_3/Run.png", frames: 7, fw: 72, scale: 1.3 },
      young: { src: "assets/knights/RUN.png", frames: 8, fw: 96, scale: 2 } 
    } 
  },
  { name: "jump", type: {
      adult: { src: "assets/knight-adult/Knight_1/Jump.png", frames: 6, fw: 81, scale: 1.3 },
      adult2: { src: "assets/knight-adult/Knight_2/Jump.png", frames: 6, fw: 81, scale: 1.3 },
      adult3: { src: "assets/knight-adult/Knight_3/Jump.png", frames: 6, fw: 81, scale: 1.3 },
      young: { src: "assets/knights/JUMP.png", frames: 5, fw: 96, scale: 2 } 
    } 
  },
  { name: "attack", type: {
      adult: { src: "assets/knight-adult/Knight_1/Attack 3.png", frames: 4, fw: 104, scale: 1.3 },
      adult2: { src: "assets/knight-adult/Knight_2/Attack 3.png", frames: 4, fw: 104, scale: 1.3 },
      adult3: { src: "assets/knight-adult/Knight_3/Attack 3.png", frames: 4, fw: 104, scale: 1.3 },
      young: { src: "assets/knights/ATTACK.png", frames: 6, fw: 96, scale: 2 } 
    } 
  },
  { name: "death", type: {
      adult: { src: "assets/knight-adult/Knight_1/Dead.png", frames: 6, fw: 78, scale: 1.3 },
      adult2: { src: "assets/knight-adult/Knight_2/Dead.png", frames: 6, fw: 78, scale: 1.3 },
      adult3: { src: "assets/knight-adult/Knight_3/Dead.png", frames: 6, fw: 78, scale: 1.3 },
      young: { src: "assets/knights/DEATH.png", frames: 12, fw: 96, scale: 2 } 
    } 
  },
  { name: "defend", type: {
      adult: { src: "assets/knight-adult/Knight_1/Defend.png", frames: 5, fw: 77, scale: 1.3 },
      adult2: { src: "assets/knight-adult/Knight_2/Defend.png", frames: 5, fw: 77, scale: 1.3 },
      adult3: { src: "assets/knight-adult/Knight_3/Defend.png", frames: 5, fw: 77, scale: 1.3 },
      young: { src: "assets/knights/DEFEND.png", frames: 6, fw: 96, scale: 2 } 
    } 
  },

  // { name: "idle", src: "assets/knight-adult/Knight_1/Idle.png", frames: 4, fw: 67, scale: 1 },
  // { name: "walk", src: "assets/knight-adult/Knight_1/Walk.png", frames: 3, fw: 74.9, scale: 1 },
  // { name: "run", src: "assets/knight-adult/Knight_1/Run.png", frames: 7, fw: 72, scale: 1 },
  // { name: "jump", src: "assets/knight-adult/Knight_1/Jump.png", frames: 6, fw: 81, scale: 1 },
  // { name: "attack", src: "assets/knight-adult/Knight_1/Attack 3.png", frames: 4, fw: 104, scale: 1 },
  // { name: "death", src: "assets/knight-adult/Knight_1/Dead.png", frames: 6, fw: 78, scale: 1 },
  // { name: "defend", src: "assets/knight-adult/Knight_1/Defend.png", frames: 5, fw: 77, scale: 1 },

  // Knight Little
  // { name: "idle", src: "assets/knights/IDLE.png", frames: 8 },
  // { name: "walk", src: "assets/knights/WALK.png", frames: 8, fw: 96, scale: 2 },
  // { name: "run", src: "assets/knights/RUN.png", frames: 8, fw: 96, scale: 2 },
  // { name: "jump", src: "assets/knights/JUMP.png", frames: 5, fw: 96, scale: 2 },
  // { name: "attack", src: "assets/knights/ATTACK.png", frames: 6, fw: 96, scale: 2 },
  // { name: "death", src: "assets/knights/DEATH.png", frames: 12, fw: 96, scale: 2 },
  // { name: "defend", src: "assets/knights/DEFEND.png", frames: 6, fw: 96, scale: 2 },
]

const animations = {}
const SCALE = 1

/* ====== PLAYER CLASS ====== */
class Player {
  constructor(data) {
    this.id = data.id
    this.name = data.name
    this.type = "young"
    this.x = Number.parseFloat(data.x) || 200
    this.y = Number.parseFloat(data.y) || 450
    this.targetX = 0
    this.targetY = 0
    this.direction = Number.parseInt(data.direction) || 1
    this.state = data.state || "idle"
    this.frameIndex = Number.parseInt(data.frame_index) || 0
    this.frameTimer = 0
    this.vx = 0
    this.vy = 0
    this.onGround = true
    this.groundY = 450
    this.playingOnce = false
    this.frozenOnLast = false

    this.isKnockedBack = false
    this.knockbackEndTime = 0

    this.chatText = ""

    // Animation speeds
    this.speeds = {
      idle: 8,
      walk: 10,
      run: 6,
      jump: 7,
      attack: 6,
      death: 4,
      defend: 4,
    }
  }

  update() {
    const now = Date.now()
    this.isKnockedBack = this.knockbackEndTime > now
    
    if (this.id !== currentPlayer?.id) {
      // smooth lerp 0.2
      this.x += (this.targetX - this.x) * 0.2
      this.y += (this.targetY - this.y) * 0.2
    } else {
      // Only update physics for current player when not knocked back
      this.updatePhysics()
      this.updateStateMovement()
    }

    this.updateFrame()
  }

  updateFromServer(serverData) {
    // Always update position from server for other players
    if (this.id !== currentPlayer?.id) {
      this.targetX = Number.parseFloat(serverData.x)
      this.targetY = Number.parseFloat(serverData.y)
      this.direction = Number.parseInt(serverData.direction)
      this.state = serverData.state
      this.type = serverData.type
      this.frameIndex = Number.parseInt(serverData.frame_index)
    }

    // Handle knockback for all players including current player
    if (serverData.knockback_until) {
      const knockbackTime = new Date(serverData.knockback_until).getTime()
      if (knockbackTime > Date.now()) {
        this.knockbackEndTime = knockbackTime
        this.x = Number.parseFloat(serverData.x)
        this.y = Number.parseFloat(serverData.y)
      }
    }
  }

  updatePhysics() {
    // Gravity
    this.vy += 0.6
    this.y += this.vy

    // Ground collision
    if (this.y >= this.groundY) {
      this.y = this.groundY
      this.vy = 0
      this.onGround = true
    }

    // Horizontal movement and bounds
    const anim = animations[this.state][this.type]
    const drawW = anim.fw * anim.scale
    this.x += this.vx
    if (this.x < 0) this.x = 0
    if (this.x + drawW > canvas.width) this.x = canvas.width - drawW
  }

  updateStateMovement() {
    if (this.playingOnce) return

    if (!this.onGround) {
      this.state = "jump"
      return
    }

    if (wantRun()) {
      this.state = "run"
    } else if (wantWalk()) {
      this.state = "walk"
    } else {
      this.state = "idle"
    }
  }

  updateFrame() {
    const anim = animations[this.state][this.type]
    const max = anim.frames

    this.frameTimer++
    if (this.frameTimer >= this.speeds[this.state]) {
      this.frameTimer = 0
      this.frameIndex++
      if (this.frameIndex >= max) {
        if (this.playingOnce) {
          if (this.frozenOnLast) {
            this.frameIndex = max - 1
          } else {
            this.playingOnce = false
            this.state = this.onGround ? "idle" : "jump"
            this.frameIndex = 0
          }
        } else {
          this.frameIndex = 0
        }
      }
    }
  }

  playOnce(newState, { freezeLast = false } = {}) {
    this.state = newState
    this.playingOnce = true
    this.frozenOnLast = freezeLast
    this.frameIndex = 0
    this.frameTimer = 0
  }

  draw() {
    const anim = animations[this.state][this.type]
    const fw = anim.fw,
      fh = anim.fh
    const sx = this.frameIndex * fw
    const sy = 0
    const dw = fw * anim.scale
    const dh = fh * anim.scale

    // Draw sprite
    ctx.save()
    ctx.translate(this.x, this.y - dh)

    if (this.direction === -1) {
      ctx.translate(dw, 0)
      ctx.scale(-1, 1)
    }

    ctx.drawImage(anim.image, sx, sy, fw, fh, 0, 0, dw, dh)
    ctx.restore()

    // Draw name
    const textX = this.x - 5 + dw / 2
    const textY = Math.max(14, this.y - dh + 20)

    ctx.font = "14px Arial"
    ctx.textAlign = "center"
    ctx.textBaseline = "bottom"

    // Highlight current player
    if (this.id === currentPlayer?.id) {
      ctx.fillStyle = "#4CAF50"
      ctx.font = "bold 14px Arial"
    } else {
      ctx.fillStyle = "white"
    }

    ctx.fillText(this.name, textX, textY)

    // Draw chat bubble if exists
    if (this.chatText && Date.now() - this.chatTime < 3000) {
      const bubbleY = this.y - dh - 20
      const text = this.chatText
      const padding = 6
      const radius = 8

      ctx.font = "12px Arial"
      ctx.textAlign = "center"
      ctx.textBaseline = "middle"

      // Hitung ukuran teks
      const textWidth = ctx.measureText(text).width
      const textHeight = 16
      const boxWidth = textWidth + padding * 2
      const boxHeight = textHeight + padding * 2

      const boxX = this.x + dw / 2 - boxWidth / 2
      const boxY = bubbleY - boxHeight

      // Gambar background bubble (rounded rect)
      ctx.beginPath()
      ctx.moveTo(boxX + radius, boxY)
      ctx.lineTo(boxX + boxWidth - radius, boxY)
      ctx.quadraticCurveTo(boxX + boxWidth, boxY, boxX + boxWidth, boxY + radius)
      ctx.lineTo(boxX + boxWidth, boxY + boxHeight - radius)
      ctx.quadraticCurveTo(boxX + boxWidth, boxY + boxHeight, boxX + boxWidth - radius, boxY + boxHeight)
      ctx.lineTo(boxX + radius, boxY + boxHeight)
      ctx.quadraticCurveTo(boxX, boxY + boxHeight, boxX, boxY + boxHeight - radius)
      ctx.lineTo(boxX, boxY + radius)
      ctx.quadraticCurveTo(boxX, boxY, boxX + radius, boxY)
      ctx.closePath()

      ctx.fillStyle = "white"
      ctx.fill()
      ctx.strokeStyle = "black"
      ctx.lineWidth = 1
      ctx.stroke()

      // Gambar segitiga penunjuk ke bawah
      const triangleSize = 8
      const triX = this.x + dw / 2
      const triY = bubbleY + 2
      ctx.beginPath()
      ctx.moveTo(triX - triangleSize, triY - 2)
      ctx.lineTo(triX + triangleSize, triY - 2)
      ctx.lineTo(triX, triY + triangleSize)
      ctx.closePath()
      ctx.fillStyle = "white"
      ctx.fill()
      ctx.stroke()

      // Gambar teks di atas bubble
      ctx.fillStyle = "black"
      ctx.fillText(text, this.x + dw / 2, boxY + boxHeight / 2)
    }
  }
}

/* ====== INPUT HANDLING ====== */
const keys = new Set()

window.addEventListener("keydown", (e) => {
  if (!gameStarted || !currentPlayer) return

  // kalau fokus di input/textarea, jangan trigger game control
  const tag = e.target.tagName.toLowerCase()
  if (tag === "input" || tag === "textarea") {
    return
  }


  keys.add(e.key)

  if (currentPlayer.isKnockedBack) return

  // Attack
  if (e.key.toLowerCase() === "z" && currentPlayer.state !== "death") {
    currentPlayer.playOnce("attack", { freezeLast: false })
    sendAttack(currentPlayer.id) 
  }

  // Death demo
  if (e.key.toLowerCase() === "k") {
    currentPlayer.playOnce("death", { freezeLast: true })
    stopWebSocketConnection()

    setTimeout(() => {
      gameStarted = false

      if (!confirm('Do you want to revive?')) {
        currentPlayer = null;
      }
    }, 2000)
  }

  // Defend
  if (e.key.toLowerCase() === "x") {
    if (currentPlayer.state !== "death" && !currentPlayer.playingOnce) {
      currentPlayer.playOnce("defend", { freezeLast: false })
    }
  }
  if (e.key.toLowerCase() === "c") {
    if (currentPlayer.type === "young") {
      currentPlayer.type = "adult"
    } else if (currentPlayer.type === "adult") {
      currentPlayer.type = "adult2"
    } else if (currentPlayer.type === "adult2") {
      currentPlayer.type = "adult3"
    } else {
      currentPlayer.type = "young"
    }

    sendChangeType(currentPlayer)
  }
})

window.addEventListener("keyup", (e) => {
  keys.delete(e.key)
})

function wantRun() {
  return keys.has("Control") && (keys.has("ArrowLeft") || keys.has("ArrowRight"))
}

function wantWalk() {
  return keys.has("ArrowLeft") || keys.has("ArrowRight") || btnMobileLeftOn || btnMobileRightOn
}

function updateCurrentPlayerMovement() {
  if (!currentPlayer || currentPlayer.playingOnce || currentPlayer.isKnockedBack) {
    currentPlayer.vx = 0
    return
  }

  // Horizontal movement
  if (keys.has("ArrowLeft") || btnMobileLeftOn) {
    currentPlayer.direction = -1
    currentPlayer.vx = wantRun() ? -5 : -3
  } else if (keys.has("ArrowRight") || btnMobileRightOn) {
    currentPlayer.direction = 1
    currentPlayer.vx = wantRun() ? 5 : 3
  } else {
    currentPlayer.vx = 0
  }

  // Jump
  if (keys.has("ArrowUp") && currentPlayer.onGround && !currentPlayer.playingOnce && currentPlayer.state !== "death") {
    currentPlayer.vy = -12
    currentPlayer.onGround = false
    currentPlayer.state = "jump"
  }
}

function showAttackEffect() {
  // Create a brief flash effect on successful hit
  const flash = document.createElement("div")
  flash.style.position = "fixed"
  flash.style.top = "0"
  flash.style.left = "0"
  flash.style.width = "100%"
  flash.style.height = "100%"
  flash.style.backgroundColor = "rgba(255, 255, 255, 0.3)"
  flash.style.pointerEvents = "none"
  flash.style.zIndex = "9999"

  document.body.appendChild(flash)

  setTimeout(() => {
    document.body.removeChild(flash)
  }, 100)
}

/* ====== GAME LOOP ====== */
function gameLoop() {
  if (!gameStarted) return

  // Update current player movement
  if (currentPlayer) {
    updateCurrentPlayerMovement()
    currentPlayer.update()
  }

  // Update other players
  Object.values(allPlayers).forEach((player) => {
    if (player.id !== currentPlayer?.id) {
      player.update()
    }
  })

  // Draw everything
  ctx.clearRect(0, 0, canvas.width, canvas.height)

  Object.values(allPlayers).forEach((player) => {
    player.draw()
  })

  animationID = requestAnimationFrame(gameLoop)
}

/* ====== MULTIPLAYER SYNC ====== */
let lastSyncTime = 0
let lastState = ''
const SYNC_INTERVAL = 50 // 20 FPS untuk update yang smooth

function syncWithServer() {
  if (!gameStarted || !currentPlayer) return

  const now = Date.now()
  if (now - lastSyncTime < SYNC_INTERVAL) return

  lastSyncTime = now
  if ((!currentPlayer.isKnockedBack) && (lastState !== 'idle')) {
    sendUpdatePlayerData({
      id: currentPlayer.id,
      x: currentPlayer.x,
      y: currentPlayer.y,
      type: currentPlayer.type,
      direction: currentPlayer.direction,
      state: currentPlayer.state,
      frame_index: currentPlayer.frameIndex,
    })
  }

  lastState = currentPlayer.state
}

setInterval(syncWithServer, SYNC_INTERVAL)

/* ====== EVENT LISTENERS ====== */

joinButton.addEventListener("click", async () => {
  const name = playerNameInput.value.trim()

  if (!name) {
    showError("Please enter your name")
    return
  }

  if (name.length > 50) {
    showError("Name is too long")
    return
  }

  joinButton.disabled = true
  joinButton.textContent = "Joining..."

  try {
    startWebSocketConnection(() => {
      sendJoinGame(name)
  
      if (isMobile()) {
        controls.style.display = "block";
        actions.style.display = "flex";
      }
    })

  } catch (error) {
    showError(error.message)
  } finally {
    joinButton.disabled = false
    joinButton.textContent = "Join Game"
  }
})

playerNameInput.addEventListener("keypress", (e) => {
  if (e.key === "Enter") {
    joinButton.click()
  }
})

leaveButton.addEventListener("click", async () => {
  sendLeaveGame()
})

chatInput.addEventListener("keydown", (e) => {
  if (e.key == "Enter") {
    currentPlayer.chatText = chatInput.value;
    currentPlayer.chatTime = Date.now()
    
    sendChat(chatInput.value)

    chatInput.value = "";
  }
})

// Handle page unload
window.addEventListener("beforeunload", async (e) => {
  if (currentPlayer) {  
    sendLeaveGame()
  }
})

window.addEventListener("unload", async () => {
  if (currentPlayer) {
    sendLeaveGame()
  }
})

/* ====== INITIALIZE GAME ====== */
;(async function init() {
  try {
    const loaded = await Promise.all(
      ASSETS.map(async (asset) => {
        const data = Object.fromEntries(
            await Promise.all(
            Object.entries(asset.type).map(async ([key, a]) => {
              const img = await loadImage(a.src)

              let frames = a.frames
              let fw = a.fw
              let scale = a.scale
              let fh = img.height
              // let fh = img.height
              
              return [key, { image: img, frames, fw, fh, scale }]
            })
          )
        )

        return [asset.name, data]
      }),
    )
    loaded.forEach(([name, data]) => (animations[name] = data))
    console.log("All sprites loaded successfully")
  } catch (err) {
    console.error(err)
    alert("Failed to load game sprites. Please check the files.")
  }
})()

function handleVirtualKey(key, isDown) {
  if (isDown) {
    if (key === "ArrowUp") {
      if (currentPlayer.onGround && !currentPlayer.playingOnce && currentPlayer.state !== "death") {
        currentPlayer.vy = -12
        currentPlayer.onGround = false
        currentPlayer.state = "jump"
      }
    }
    if (key === "ArrowLeft") {
      btnMobileLeftOn = true
      currentPlayer.state = "walk";
    }
    if (key === "ArrowRight") {
      btnMobileRightOn = true
      currentPlayer.state = "walk";
    }
    if (key.toLowerCase() === "z") {
      if (!gameStarted || !currentPlayer) return

      currentPlayer.playOnce("attack", { freezeLast: false })
      sendAttack(currentPlayer.id) 
    }
    if (key.toLowerCase() === "x") {
      if (!gameStarted || !currentPlayer) return

      if (currentPlayer.state !== "death" && !currentPlayer.playingOnce) {
        currentPlayer.playOnce("defend", { freezeLast: false })
      }
    }
    if (key.toLowerCase() === "c") {
      if (currentPlayer.type === "young") {
        currentPlayer.type = "adult"
      } else if (currentPlayer.type === "adult") {
        currentPlayer.type = "adult2"
      } else if (currentPlayer.type === "adult2") {
        currentPlayer.type = "adult3"
      } else {
        currentPlayer.type = "young"
      }

      sendChangeType(currentPlayer)
    }
  } else {
    if (["ArrowLeft", "ArrowRight"].includes(key)) {
      if (key === "ArrowLeft") {
        btnMobileLeftOn = false
      }
      if (key === "ArrowRight") {
        btnMobileRightOn = false
      }

      currentPlayer.vx = 0
      currentPlayer.state = "idle";
    }
  }
}

document.querySelectorAll(".mobile-btn, .action-btn").forEach(btn => {
  btn.addEventListener("touchstart", e => {
    e.preventDefault();
    handleVirtualKey(btn.dataset.key, true);
  });

  btn.addEventListener("touchend", e => {
    e.preventDefault();
    handleVirtualKey(btn.dataset.key, false);
  });
});

function isMobile() {
  return /Mobi|Android|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini/i.test(
    navigator.userAgent
  );
}

if (!isMobile()) {
  document.body.style.width = "1000px"
  controls.style.display = "none";
  actions.style.display = "none";
} else {
  document.getElementById("info-controls").remove();
}