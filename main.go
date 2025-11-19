package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type User struct {
	ID   int
	Name string
}

type Server struct {
	db    map[int]*User
	cache map[int]*User
	dbhit int
}

func NewServer() *Server {
	db := make(map[int]*User)
	// make up 100 users
	for i := 0; i < 100; i++ {
		db[i+1] = &User{
			ID:   i + 1,
			Name: fmt.Sprintf("User %d", i+1),
		}
	}
	return &Server{
		db:    db,
		cache: make(map[int]*User),
		dbhit: 0,
	}
}

func (s *Server) getFromCache(id int) *User {
	user, ok := s.cache[id]
	if !ok {
		return nil
	}
	return user
}

func (s *Server) setCache(user *User) {
	s.cache[user.ID] = user
}

func (s *Server) GetUserById(w http.ResponseWriter, r *http.Request) {

	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	// first hit the cache
	user := s.getFromCache(id)
	if user != nil {
		json.NewEncoder(w).Encode(user)
		return
	}

	user, ok := s.db[id]
	if !ok {
		http.Error(w, "User not found", http.StatusNotFound)
	}
	s.dbhit++

	s.setCache(user)
	json.NewEncoder(w).Encode(user)
}
