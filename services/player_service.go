package services

import (
	"battle-game/models"
	"battle-game/utils"
	"fmt"
	"math"
	"math/rand/v2"
	"sync"
	"time"
)

type PlayerService struct {
	players map[int]*models.Player // simpan state player di memory
	mutex   sync.RWMutex           // supaya aman untuk concurrent access
	nextID  int                    // auto increment id untuk player baru
}

func NewPlayerService() *PlayerService {
	return &PlayerService{
		players: make(map[int]*models.Player),
		nextID:  1,
	}
}

func randRange(min, max int) int {
	return rand.IntN(max-min) + min
}

func (ps *PlayerService) JoinGame(name string) (*models.APIResponse, error) {
	ps.mutex.Lock()
	defer ps.mutex.Unlock()

	// cek existing player
	for _, p := range ps.players {
		if p.Name == name {
			p.IsOnline = true
			p.State = "idle"
			p.Type = "young"
			p.LastUpdate = time.Now()

			return &models.APIResponse{
				Success: true,
				Player:  p,
				Message: "Welcome back!",
			}, nil
		}
	}

	// buat player baru
	id := ps.nextID
	ps.nextID++

	x := randRange(100, 700)

	player := &models.Player{
		ID:         id,
		Name:       name,
		Type:       "young",
		X:          float64(x),
		Y:          450,
		Direction:  1,
		State:      "idle",
		IsOnline:   true,
		LastUpdate: time.Now(),
	}

	ps.players[id] = player

	return &models.APIResponse{
		Success: true,
		Player:  player,
		Message: "Welcome to the game!",
	}, nil
}

func (ps *PlayerService) GetAllPlayers() []*models.Player {
	ps.mutex.RLock()
	defer ps.mutex.RUnlock()

	var result []*models.Player
	for _, p := range ps.players {
		if p.IsOnline {
			result = append(result, p)
		}
	}
	return result
}

func (ps *PlayerService) GetPlayer(playerID int) (*models.Player, error) {
	ps.mutex.RLock()
	defer ps.mutex.RUnlock()

	var result = ps.players[playerID]

	return result, nil
}

func (ps *PlayerService) UpdatePlayer(id int, data *models.UpdatePlayerRequest) (*models.APIResponse, error) {
	ps.mutex.Lock()
	defer ps.mutex.Unlock()

	player, ok := ps.players[id]
	if !ok {
		return &models.APIResponse{Success: false, Message: "Player not found"}, nil
	}

	// cek knockback
	inKnockback := player.KnockbackUntil != nil && player.KnockbackUntil.After(time.Now())

	if inKnockback {
		player.Direction = data.Direction
		player.State = data.State
		player.Type = data.Type
		player.FrameIndex = data.FrameIndex
		player.LastUpdate = time.Now()
	} else {
		player.X = data.X
		player.Y = data.Y
		player.Direction = data.Direction
		player.State = data.State
		player.Type = data.Type
		player.FrameIndex = data.FrameIndex
		player.LastUpdate = time.Now()
		player.KnockbackUntil = nil
	}

	return &models.APIResponse{Success: true, Player: player}, nil
}

func (ps *PlayerService) ProcessAttack(attackerID int) (*models.AttackResponse, error) {
	ps.mutex.Lock()
	defer ps.mutex.Unlock()

	attacker, ok := ps.players[attackerID]
	if !ok {
		return &models.AttackResponse{Success: false, Message: "Attacker not found"}, nil
	}

	var hitPlayers []models.HitPlayer
	attackRange := 80.0

	for _, player := range ps.players {
		if player.ID == attackerID || !player.IsOnline {
			continue
		}

		if player.State == "defend" {
			continue
		}

		distance := math.Abs(player.X - attacker.X)
		inRange := false

		if attacker.Direction == 1 { // kanan
			inRange = (player.X > attacker.X) && (distance <= attackRange)
		} else { // kiri
			inRange = (player.X < attacker.X) && (distance <= attackRange)
		}

		if inRange {
			knockbackForce := 100.0
			newX := player.X + (float64(attacker.Direction) * knockbackForce)
			newX = utils.Clamp(newX, 0, 936)

			endTime := time.Now().Add(1500 * time.Millisecond)
			player.X = newX
			player.KnockbackUntil = &endTime
			player.LastUpdate = time.Now()

			hitPlayers = append(hitPlayers, models.HitPlayer{
				ID:   player.ID,
				Name: player.Name,
				OldX: player.X,
				NewX: newX,
			})
		}
	}

	return &models.AttackResponse{
		Success:    true,
		HitPlayers: hitPlayers,
		HitCount:   len(hitPlayers),
	}, nil
}

func (ps *PlayerService) LeaveGame(playerID int) error {
	ps.mutex.Lock()
	defer ps.mutex.Unlock()

	if _, exists := ps.players[playerID]; exists {
		delete(ps.players, playerID)
		return nil
	}

	return fmt.Errorf("player not found")
}
