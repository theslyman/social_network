package models

import "time"

type FollowStatus string

const (
	FollowStatusPending  FollowStatus = "pending"
	FollowStatusAccepted FollowStatus = "accepted"
	FollowStatusDeclined FollowStatus = "declined"
	FollowStatusBlocked  FollowStatus = "blocked"
)

type Follow struct {
	ID          int64        `db:"id"`
	FollowerID  int64        `db:"follower_id"`
	FollowedID  int64        `db:"followed_id"`
	Status      FollowStatus `db:"status"`
	RequestedAt time.Time    `db:"requested_at"`
	RespondedAt *time.Time   `db:"responded_at"`
	UpdatedAt   time.Time    `db:"updated_at"`
}
