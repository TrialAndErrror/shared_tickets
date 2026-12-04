package main

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Part is one person's slice of responsibility on a ticket.
type Part struct {
	ID        string     `json:"id" bson:"id"`
	Owner     string     `json:"owner" bson:"owner"`
	Title     string     `json:"title" bson:"title"`
	StartDate string     `json:"startDate" bson:"startDate"` // YYYY-MM-DD, optional
	DueDate   string     `json:"dueDate" bson:"dueDate"`     // YYYY-MM-DD, optional
	Done      bool       `json:"done" bson:"done"`
	DoneAt    *time.Time `json:"doneAt,omitempty" bson:"doneAt,omitempty"`
}

// Ticket is complete only when it has parts and every part is done.
type Ticket struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Title       string             `json:"title" bson:"title"`
	Description string             `json:"description" bson:"description"`
	Category    string             `json:"category" bson:"category"`
	Parts       []Part             `json:"parts" bson:"parts"`
	Complete    bool               `json:"complete" bson:"complete"` // derived, stored so it can be queried
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
}

func (t *Ticket) recompute() {
	t.Complete = len(t.Parts) > 0
	for _, p := range t.Parts {
		if !p.Done {
			t.Complete = false
			return
		}
	}
}
