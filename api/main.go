package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type server struct{ col *mongo.Collection }

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(env("MONGO_URI", "mongodb://localhost:27017")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("mongo unreachable: ", err)
	}
	s := &server{col: client.Database(env("MONGO_DB", "shared_tickets")).Collection("tickets")}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/tickets", s.list)
	mux.HandleFunc("POST /api/tickets", s.create)
	mux.HandleFunc("GET /api/tickets/{id}", s.get)
	mux.HandleFunc("PUT /api/tickets/{id}", s.update)
	mux.HandleFunc("DELETE /api/tickets/{id}", s.remove)
	mux.HandleFunc("POST /api/tickets/{id}/parts", s.addPart)
	mux.HandleFunc("PATCH /api/tickets/{id}/parts/{pid}", s.patchPart)
	mux.HandleFunc("DELETE /api/tickets/{id}/parts/{pid}", s.deletePart)

	addr := env("ADDR", ":8080")
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, cors(mux)))
}

func cors(next http.Handler) http.Handler {
	origin := env("CORS_ORIGIN", "http://localhost:5173")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-User")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// actor is who made the request. There are no accounts: the UI sends the name
// the person typed in the header, and it may be empty.
func actor(r *http.Request) string {
	n := r.Header.Get("X-User")
	if u, err := url.QueryUnescape(n); err == nil {
		n = u
	}
	n = strings.TrimSpace(n)
	if r := []rune(n); len(r) > 40 {
		n = string(r[:40])
	}
	return n
}

func newID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func oid(w http.ResponseWriter, r *http.Request) (primitive.ObjectID, bool) {
	id, err := primitive.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		fail(w, 400, "invalid id")
		return id, false
	}
	return id, true
}

func (s *server) load(w http.ResponseWriter, r *http.Request, id primitive.ObjectID) (*Ticket, bool) {
	var t Ticket
	if err := s.col.FindOne(r.Context(), bson.M{"_id": id}).Decode(&t); err != nil {
		if err == mongo.ErrNoDocuments {
			fail(w, 404, "not found")
		} else {
			fail(w, 500, err.Error())
		}
		return nil, false
	}
	t.normalize()
	return &t, true
}

func (s *server) save(w http.ResponseWriter, r *http.Request, t *Ticket) {
	t.sync(actor(r))
	t.UpdatedAt = time.Now().UTC()
	if t.Parts == nil {
		t.Parts = []Part{}
	}
	if _, err := s.col.ReplaceOne(r.Context(), bson.M{"_id": t.ID}, t); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, t)
}

func (s *server) list(w http.ResponseWriter, r *http.Request) {
	cur, err := s.col.Find(r.Context(), bson.M{}, options.Find().SetSort(bson.M{"createdAt": 1}))
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	out := []Ticket{}
	if err := cur.All(r.Context(), &out); err != nil {
		fail(w, 500, err.Error())
		return
	}
	for i := range out {
		out[i].normalize()
	}
	writeJSON(w, 200, out)
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var t Ticket
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil || t.Title == "" {
		fail(w, 400, "title required")
		return
	}
	by := actor(r)
	t.ID = primitive.NewObjectID()
	t.CreatedAt = time.Now().UTC()
	t.CreatedBy = by
	t.Status, t.CompletedAt, t.Complete, t.History = "Not Started", nil, false, nil
	t.log(by, "created", "", "", "")
	for i := range t.Parts {
		t.Parts[i].ID = newID()
		t.Parts[i].Done, t.Parts[i].DoneAt = false, nil
	}
	t.UpdatedAt = t.CreatedAt
	if t.Parts == nil {
		t.Parts = []Part{}
	}
	if _, err := s.col.InsertOne(r.Context(), t); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, t)
}

func (s *server) get(w http.ResponseWriter, r *http.Request) {
	id, ok := oid(w, r)
	if !ok {
		return
	}
	if t, ok := s.load(w, r, id); ok {
		writeJSON(w, 200, t)
	}
}

// update changes ticket-level fields only; parts have their own endpoints.
func (s *server) update(w http.ResponseWriter, r *http.Request) {
	id, ok := oid(w, r)
	if !ok {
		return
	}
	var in struct {
		Title, Description, Category, Status *string
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		fail(w, 400, "bad json")
		return
	}
	t, ok := s.load(w, r, id)
	if !ok {
		return
	}
	if in.Title != nil {
		t.Title = *in.Title
	}
	if in.Description != nil {
		t.Description = *in.Description
	}
	if in.Category != nil {
		t.Category = *in.Category
	}
	if in.Status != nil {
		if !validStatus(*in.Status) {
			fail(w, 400, "invalid status")
			return
		}
		by := actor(r)
		// Marking a ticket Done by hand means its parts are done too.
		if *in.Status == "Done" {
			now := time.Now().UTC()
			for i := range t.Parts {
				if p := &t.Parts[i]; !p.Done {
					p.Done, p.DoneAt = true, &now
					t.log(by, "part_done", "", "", p.Owner)
				}
			}
		}
		t.setStatus(*in.Status, by, "")
	}
	s.save(w, r, t)
}

func (s *server) remove(w http.ResponseWriter, r *http.Request) {
	id, ok := oid(w, r)
	if !ok {
		return
	}
	if _, err := s.col.DeleteOne(r.Context(), bson.M{"_id": id}); err != nil {
		fail(w, 500, err.Error())
		return
	}
	w.WriteHeader(204)
}

func (s *server) addPart(w http.ResponseWriter, r *http.Request) {
	id, ok := oid(w, r)
	if !ok {
		return
	}
	var p Part
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.Owner == "" {
		fail(w, 400, "owner required")
		return
	}
	t, ok := s.load(w, r, id)
	if !ok {
		return
	}
	p.ID, p.Done, p.DoneAt = newID(), false, nil
	t.Parts = append(t.Parts, p)
	t.log(actor(r), "part_added", "", p.DueDate, p.Owner)
	s.save(w, r, t)
}

func (s *server) patchPart(w http.ResponseWriter, r *http.Request) {
	id, ok := oid(w, r)
	if !ok {
		return
	}
	var in struct {
		Owner, Title, StartDate, DueDate *string
		Done                             *bool
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		fail(w, 400, "bad json")
		return
	}
	t, ok := s.load(w, r, id)
	if !ok {
		return
	}
	for i := range t.Parts {
		p := &t.Parts[i]
		if p.ID != r.PathValue("pid") {
			continue
		}
		if in.Owner != nil {
			p.Owner = *in.Owner
		}
		if in.Title != nil {
			p.Title = *in.Title
		}
		if in.StartDate != nil {
			p.StartDate = *in.StartDate
		}
		if in.DueDate != nil && *in.DueDate != p.DueDate {
			t.log(actor(r), "due_changed", p.DueDate, *in.DueDate, p.Owner)
			p.DueDate = *in.DueDate
		}
		if in.Done != nil && *in.Done != p.Done {
			p.Done = *in.Done
			if p.Done {
				now := time.Now().UTC()
				p.DoneAt = &now
				t.log(actor(r), "part_done", "", "", p.Owner)
			} else {
				p.DoneAt = nil
				t.log(actor(r), "part_undone", "", "", p.Owner)
			}
		}
		s.save(w, r, t)
		return
	}
	fail(w, 404, "part not found")
}

func (s *server) deletePart(w http.ResponseWriter, r *http.Request) {
	id, ok := oid(w, r)
	if !ok {
		return
	}
	t, ok := s.load(w, r, id)
	if !ok {
		return
	}
	kept := t.Parts[:0]
	for _, p := range t.Parts {
		if p.ID != r.PathValue("pid") {
			kept = append(kept, p)
		} else {
			t.log(actor(r), "part_removed", "", "", p.Owner)
		}
	}
	t.Parts = kept
	s.save(w, r, t)
}
