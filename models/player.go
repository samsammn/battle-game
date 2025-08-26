package models

import (
	"database/sql/driver"
	"time"
)

type Player struct {
	ID             int        `json:"id"`
	Name           string     `json:"name"`
	Type           string     `json:"type"`
	X              float64    `json:"x"`
	Y              float64    `json:"y"`
	Direction      int        `json:"direction"`
	State          string     `json:"state"`
	FrameIndex     int        `json:"frame_index"`
	IsOnline       bool       `json:"is_online"`
	LastUpdate     time.Time  `json:"last_update"`
	KnockbackUntil *time.Time `json:"knockback_until,omitempty"`
	Dirty          bool
}

type PlayerStatus struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	State string  `json:"state"`
}

type NullTime struct {
	Time  time.Time
	Valid bool
}

func (nt *NullTime) Scan(value interface{}) error {
	if value == nil {
		nt.Valid = false
		return nil
	}
	nt.Time = value.(time.Time)
	nt.Valid = true
	return nil
}

func (nt NullTime) Value() (driver.Value, error) {
	if !nt.Valid {
		return nil, nil
	}
	return nt.Time, nil
}

type JoinGameRequest struct {
	Name string  `json:"name"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

type UpdatePlayerRequest struct {
	ID         int     `json:"id"`
	Type       string  `json:"type"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Direction  int     `json:"direction"`
	State      string  `json:"state"`
	FrameIndex int     `json:"frame_index"`
}

type AttackRequest struct {
	AttackerID int `json:"attacker_id"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Player  *Player     `json:"player,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

type AttackResponse struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message,omitempty"`
	HitPlayers []HitPlayer `json:"hitPlayers,omitempty"`
	HitCount   int         `json:"hit_count"`
}

type HitPlayer struct {
	ID   int     `json:"id"`
	Name string  `json:"name"`
	OldX float64 `json:"old_x"`
	NewX float64 `json:"new_x"`
}
