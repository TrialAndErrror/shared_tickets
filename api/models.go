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

var statuses = []string{"Not Started", "In Progress", "In Review", "Done"}

func validStatus(s string) bool {
	for _, v := range statuses {
		if v == s {
			return true
		}
	}
	return false
}

// Event is one entry in a ticket's audit log. Type is one of: created, status,
// part_added, part_removed, part_done, part_undone, due_changed.
type Event struct {
	At     time.Time `json:"at" bson:"at"`
	By     string    `json:"by" bson:"by"`
	Type   string    `json:"type" bson:"type"`
	From   string    `json:"from,omitempty" bson:"from,omitempty"`
	To     string    `json:"to,omitempty" bson:"to,omitempty"`
	Detail string    `json:"detail,omitempty" bson:"detail,omitempty"`
}

// Ticket status is manual, but kept in step with its parts: when every part is
// done the ticket becomes Done; reopening a part moves a Done ticket back to
// In Progress. Projected date = latest part due date; actual = CompletedAt.
type Ticket struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Title       string             `json:"title" bson:"title"`
	Description string             `json:"description" bson:"description"`
	Category    string             `json:"category" bson:"category"`
	Status      string             `json:"status" bson:"status"`
	CreatedBy   string             `json:"createdBy" bson:"createdBy"` // empty if the creator had no name set
	CompletedAt *time.Time         `json:"completedAt,omitempty" bson:"completedAt,omitempty"`
	History     []Event            `json:"history" bson:"history"`
	Parts       []Part             `json:"parts" bson:"parts"`
	Complete    bool               `json:"complete" bson:"complete"` // derived, stored so it can be queried
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
}

func (t *Ticket) log(by, typ, from, to, detail string) {
	t.History = append(t.History, Event{At: time.Now().UTC(), By: by, Type: typ, From: from, To: to, Detail: detail})
}

func (t *Ticket) setStatus(to, by, detail string) {
	if t.Status == to {
		return
	}
	t.log(by, "status", t.Status, to, detail)
	t.Status = to
	if to == "Done" {
		now := time.Now().UTC()
		t.CompletedAt = &now
	} else {
		t.CompletedAt = nil
	}
}

// normalize fills fields missing on tickets created before status existed.
func (t *Ticket) normalize() {
	if t.Status == "" {
		t.Status = "Not Started"
		if t.Complete {
			t.Status = "Done"
		}
	}
	if t.History == nil {
		t.History = []Event{}
	}
	t.Complete = t.Status == "Done"
}

// sync reconciles status with parts, then derives Complete.
func (t *Ticket) sync(by string) {
	t.normalize()
	if len(t.Parts) > 0 {
		all := true
		for _, p := range t.Parts {
			if !p.Done {
				all = false
				break
			}
		}
		if all && t.Status != "Done" {
			t.setStatus("Done", by, "all parts done")
		} else if !all && t.Status == "Done" {
			t.setStatus("In Progress", by, "a part was reopened")
		}
	}
	t.Complete = t.Status == "Done"
}
