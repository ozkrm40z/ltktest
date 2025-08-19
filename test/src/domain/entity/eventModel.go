package entity

import "time"

type EventModel struct {
	Id          string
	Title       string
	Description string
	StartTime   time.Time
	EndTime     time.Time
	CreatedAt   time.Time
}
