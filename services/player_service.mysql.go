package services

import (
	"battle-game/models"
	"battle-game/utils"
	"database/sql"
	"fmt"
	"math"
	"time"
)

type PlayerServiceMysql struct {
	db *sql.DB
}

func NewPlayerServiceMysql(db *sql.DB) *PlayerServiceMysql {
	return &PlayerServiceMysql{db: db}
}

func (ps *PlayerServiceMysql) JoinGame(name string) (*models.APIResponse, error) {
	if name == "" {
		return &models.APIResponse{
			Success: false,
			Message: "Name is required",
		}, nil
	}

	if len(name) > 50 {
		return &models.APIResponse{
			Success: false,
			Message: "Name too long",
		}, nil
	}

	// Check if player already exists
	existingPlayer, err := ps.getPlayerByName(name)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	if existingPlayer != nil {
		// Update existing player as online
		err = ps.updateExistingPlayer(existingPlayer.ID, existingPlayer.X, existingPlayer.Y)
		if err != nil {
			return nil, err
		}

		updatedPlayer, err := ps.GetPlayer(existingPlayer.ID)
		if err != nil {
			return nil, err
		}

		return &models.APIResponse{
			Success: true,
			Player:  updatedPlayer,
			Message: "Welcome back!",
		}, nil
	}

	// Create new player
	playerID, err := ps.createNewPlayer(name, 200, 390)
	if err != nil {
		return nil, err
	}

	newPlayer, err := ps.GetPlayer(playerID)
	if err != nil {
		return nil, err
	}

	return &models.APIResponse{
		Success: true,
		Player:  newPlayer,
		Message: "Welcome to the game!",
	}, nil
}

func (ps *PlayerServiceMysql) GetPlayer(id int) (*models.Player, error) {
	query := `SELECT id, name, x, y, direction, state, frame_index, is_online, last_update, knockback_until 
			  FROM players WHERE id = ?`

	row := ps.db.QueryRow(query, id)

	player := &models.Player{}
	var knockbackUntil models.NullTime

	err := row.Scan(&player.ID, &player.Name, &player.X, &player.Y, &player.Direction,
		&player.State, &player.FrameIndex, &player.IsOnline, &player.LastUpdate, &knockbackUntil)

	if err != nil {
		return nil, err
	}

	if knockbackUntil.Valid {
		player.KnockbackUntil = &knockbackUntil.Time
	}

	return player, nil
}

func (ps *PlayerServiceMysql) GetAllPlayers() ([]*models.Player, error) {
	query := `SELECT id, name, x, y, direction, state, frame_index, is_online, last_update, knockback_until 
			  FROM players WHERE is_online = TRUE`

	rows, err := ps.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []*models.Player
	for rows.Next() {
		player := &models.Player{}
		var knockbackUntil models.NullTime

		err := rows.Scan(&player.ID, &player.Name, &player.X, &player.Y, &player.Direction,
			&player.State, &player.FrameIndex, &player.IsOnline, &player.LastUpdate, &knockbackUntil)

		if err != nil {
			return nil, err
		}

		if knockbackUntil.Valid {
			player.KnockbackUntil = &knockbackUntil.Time
		}

		players = append(players, player)
	}

	return players, nil
}

func (ps *PlayerServiceMysql) UpdatePlayer(id int, data *models.UpdatePlayerRequest) (*models.APIResponse, error) {
	// Check if player is in knockback
	player, err := ps.GetPlayer(id)
	if err != nil {
		return nil, err
	}

	isInKnockback := false
	if player.KnockbackUntil != nil {
		isInKnockback = player.KnockbackUntil.After(time.Now())
	}

	var query string
	var args []interface{}

	if isInKnockback {
		// Only update non-position fields during knockback
		query = `UPDATE players SET direction = ?, state = ?, frame_index = ?, last_update = NOW() WHERE id = ?`
		args = []interface{}{data.Direction, data.State, data.FrameIndex, id}
	} else {
		// Update all fields and clear knockback

		if data.State == "idle" {
			query = `UPDATE players SET x = ?, y = ?, direction = ?, state = ?, frame_index = ?, 
				 knockback_until = NULL WHERE id = ?`
		} else {
			query = `UPDATE players SET x = ?, y = ?, direction = ?, state = ?, frame_index = ?, 
				 knockback_until = NULL, last_update = NOW() WHERE id = ?`
		}

		args = []interface{}{data.X, data.Y, data.Direction, data.State, data.FrameIndex, id}
	}

	_, err = ps.db.Exec(query, args...)
	if err != nil {
		return nil, err
	}

	updatedPlayer, err := ps.GetPlayer(id)
	if err != nil {
		return nil, err
	}

	return &models.APIResponse{
		Success: true,
		Player:  updatedPlayer,
	}, nil
}

func (ps *PlayerServiceMysql) LeaveGame(id int) error {
	query := `UPDATE players SET is_online = FALSE WHERE id = ?`
	_, err := ps.db.Exec(query, id)
	return err
}

func (ps *PlayerServiceMysql) CleanupInactivePlayers() error {
	query := `UPDATE players SET is_online = FALSE WHERE last_update < DATE_SUB(NOW(), INTERVAL 120 SECOND)`
	_, err := ps.db.Exec(query)
	return err
}

func (ps *PlayerServiceMysql) ProcessAttack(attackerID int) (*models.AttackResponse, error) {
	// Get attacker data
	attacker, err := ps.GetPlayer(attackerID)
	if err != nil {
		return &models.AttackResponse{
			Success: false,
			Message: "Attacker not found",
		}, nil
	}

	// Get all active players except the attacker
	query := `SELECT id, name, x, y, direction, state, frame_index, is_online, last_update, knockback_until 
			  FROM players WHERE is_online = TRUE AND id != ? AND last_update > DATE_SUB(NOW(), INTERVAL 30 SECOND)`

	rows, err := ps.db.Query(query, attackerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hitPlayers []models.HitPlayer
	attackRange := 80.0

	for rows.Next() {
		player := &models.Player{}
		var knockbackUntil models.NullTime

		err := rows.Scan(&player.ID, &player.Name, &player.X, &player.Y, &player.Direction,
			&player.State, &player.FrameIndex, &player.IsOnline, &player.LastUpdate, &knockbackUntil)

		if err != nil {
			continue
		}

		// Skip if player is defending
		if player.State == "defend" {
			continue
		}

		distance := math.Abs(player.X - attacker.X)
		inRange := false

		// Check if player is in attack range and in the right direction
		if attacker.Direction == 1 { // Attacking right
			inRange = (player.X > attacker.X) && (distance <= attackRange)
		} else { // Attacking left
			inRange = (player.X < attacker.X) && (distance <= attackRange)
		}

		if inRange {
			// Calculate knockback
			knockbackForce := 100.0
			newX := player.X + (float64(attacker.Direction) * knockbackForce)

			// Keep player within bounds
			newX = utils.Clamp(newX, 0, 936) // 1000 - 64 (player width)

			knockbackEndTime := time.Now().Add(1500 * time.Millisecond)

			// Update player position and knockback
			updateQuery := `UPDATE players SET x = ?, knockback_until = ?, last_update = NOW() WHERE id = ?`
			_, err = ps.db.Exec(updateQuery, newX, knockbackEndTime, player.ID)

			if err == nil {
				hitPlayers = append(hitPlayers, models.HitPlayer{
					ID:   player.ID,
					Name: player.Name,
					OldX: player.X,
					NewX: newX,
				})
			}
		}
	}

	return &models.AttackResponse{
		Success:    true,
		HitPlayers: hitPlayers,
		HitCount:   len(hitPlayers),
	}, nil
}

func (ps *PlayerServiceMysql) StartCleanupRoutine() {
	ticker := time.NewTicker(120 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if err := ps.CleanupInactivePlayers(); err != nil {
			fmt.Printf("Cleanup error: %v\n", err)
		}
	}
}

// Helper methods
func (ps *PlayerServiceMysql) getPlayerByName(name string) (*models.Player, error) {
	query := `SELECT id, name, x, y, direction, state, frame_index, is_online, last_update, knockback_until 
			  FROM players WHERE name = ?`

	row := ps.db.QueryRow(query, name)

	player := &models.Player{}
	var knockbackUntil models.NullTime

	err := row.Scan(&player.ID, &player.Name, &player.X, &player.Y, &player.Direction,
		&player.State, &player.FrameIndex, &player.IsOnline, &player.LastUpdate, &knockbackUntil)

	if err != nil {
		return nil, err
	}

	if knockbackUntil.Valid {
		player.KnockbackUntil = &knockbackUntil.Time
	}

	return player, nil
}

func (ps *PlayerServiceMysql) updateExistingPlayer(id int, x, y float64) error {
	query := `UPDATE players SET is_online = TRUE, x = ?, y = ?, state = 'idle', 
			  direction = 1, frame_index = 0, last_update = NOW() WHERE id = ?`
	_, err := ps.db.Exec(query, x, y, id)
	return err
}

func (ps *PlayerServiceMysql) createNewPlayer(name string, x, y float64) (int, error) {
	query := `INSERT INTO players (name, x, y, direction, state, frame_index, is_online, last_update) 
			  VALUES (?, ?, ?, 1, 'idle', 0, TRUE, NOW())`

	result, err := ps.db.Exec(query, name, x, y)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	return int(id), err
}
