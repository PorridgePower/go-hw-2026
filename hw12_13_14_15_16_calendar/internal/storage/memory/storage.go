package memorystorage

import (
	"context"
	"maps"
	"slices"
	"sort"
	"sync"
	"time"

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
		idx:   0,
	}
}

func (s *Storage) Connect(_ context.Context) error { return nil }

func (s *Storage) Close(_ context.Context) error { return nil }

func (s *Storage) getEventsInInterval(ctx context.Context, start, end time.Time) ([]storage.Event, error) {
	events, err := s.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var results []storage.Event
	for _, event := range events {
		if event.StartTime.Before(end) && event.EndTime.After(start) {
			results = append(results, event)
		}
	}
	return results, nil
}

func (s *Storage) Add(_ context.Context, event storage.Event) (*storage.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.idx++
	event.ID = s.idx
	s.items[s.idx] = event
	copyEvent := event
	return &copyEvent, nil
}

func (s *Storage) Update(_ context.Context, event storage.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.items[event.ID]
	if !ok {
		return storage.ErrEventNotFound
	}
	s.items[event.ID] = event
	return nil
}

func (s *Storage) Delete(_ context.Context, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.items[id]
	if !ok {
		return storage.ErrEventNotFound
	}
	delete(s.items, id)
	return nil
}

func (s *Storage) Get(_ context.Context, id int) (*storage.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	event, ok := s.items[id]
	if !ok {
		return nil, storage.ErrEventNotFound
	}
	copyEvent := event
	return &copyEvent, nil
}

func (s *Storage) GetAll(_ context.Context) ([]storage.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	events := slices.Collect(maps.Values(s.items))

	sort.Slice(events, func(i, j int) bool {
		return events[i].StartTime.Before(events[j].StartTime)
	})

	return events, nil
}

func (s *Storage) GetEventsByDay(ctx context.Context, date time.Time) ([]storage.Event, error) {
	dateUTC := date.UTC()
	intervalStart := time.Date(dateUTC.Year(), dateUTC.Month(), dateUTC.Day(), 0, 0, 0, 0, time.UTC)
	intervalEnd := intervalStart.AddDate(0, 0, 1)

	return s.getEventsInInterval(ctx, intervalStart, intervalEnd)
}

func (s *Storage) GetEventsByWeek(ctx context.Context, date time.Time) ([]storage.Event, error) {
	dateUTC := date.UTC()
	intervalStart := time.Date(dateUTC.Year(), dateUTC.Month(), dateUTC.Day(), 0, 0, 0, 0, time.UTC)
	intervalEnd := intervalStart.AddDate(0, 0, 7)

	return s.getEventsInInterval(ctx, intervalStart, intervalEnd)
}

func (s *Storage) GetEventsByMonth(ctx context.Context, date time.Time) ([]storage.Event, error) {
	dateUTC := date.UTC()
	intervalStart := time.Date(dateUTC.Year(), dateUTC.Month(), dateUTC.Day(), 0, 0, 0, 0, time.UTC)
	intervalEnd := intervalStart.AddDate(0, 1, 0)

	return s.getEventsInInterval(ctx, intervalStart, intervalEnd)
}
