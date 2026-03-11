package models

import "time"

type BoardMemeber struct {
	BoardD   int64 `json:"board_internal_id" db:"board_internal_id" gorm:"column:board_internal_id;primaryKey" `
	UserID   int64 `json:"user_internal_id" db:"user-internal_id" gorm:"column:user_internal_id";primaryKey `
	JoinedAT time.Time `json:"joinedAt:" db:"joined_at"`
}