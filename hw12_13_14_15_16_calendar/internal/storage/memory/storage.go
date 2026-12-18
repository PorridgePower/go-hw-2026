package memorystorage

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"sync"

	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/storage"
)

type Storage struct {
	idx   int
	items map[int]storage.Event
	mu    sync.RWMutex
}

func New() *Storage {
	return &Storage{
		items: make(map[int]storage.Event),
		idx:   1,
	}
}

func (s *Storage) Add(ctx context.Context, event *storage.Event) (storage.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.idx++
	event.ID = strconv.Itoa(s.idx)
	s.items[s.idx] = *event
	return *event, nil
}

func (s *Storage) Update(ctx context.Context, event storage.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx, err := strconv.Atoi(event.ID)
	if err != nil {
		return storage.ErrEventNotFound
	}
	_, ok := s.items[idx]
	if !ok {
		return err
	}
	s.items[idx] = event
	return nil
}
func (s *Storage) Remove(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx, err := strconv.Atoi(id)
	if err != nil {
		return storage.ErrEventNotFound
	}
	delete(s.items, idx)
	return nil
}
func (s *Storage) Get(ctx context.Context, id string) (storage.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx, err := strconv.Atoi(id)
	if err != nil {
		return storage.Event{}, err
	}
	event, ok := s.items[idx]
	if !ok {
		return storage.Event{}, storage.ErrEventNotFound
	}
	return event, nil
}
func (s *Storage) GetAll(ctx context.Context) ([]storage.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Collect(maps.Values(s.items)), nil
}
