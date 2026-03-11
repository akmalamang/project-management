package models

import (
	"time"

	"github.com/google/uuid"
)

type Board struct {
	InternalID int64 `json:"internal_id" db:"internal_id" gorm:"primaryKey;autoIncrement"`
	PublicID   uuid.UUID `json:"public_id" db:"public_id"`
	Title string `json:"title" db:"title"`
	Description string `json:"description" db:"description"`
	OwnerID int64 `json:"owner_internal_id" db:"owner_internal_id" gorm:coloumn:owner_internal_id`
	OwnerPublicID uuid.UUID `json:owner_public_id db:"owner_public_id"` 
	CreateAt time.Time `json:"created_at" db:"created_at"`
	Duedate *time.Time `json:"due_date,omitempty" db:"due_date"` //  artinya menyimpan variabel lain yang menyimpan tanggal tersebut 
}