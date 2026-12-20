package memorystorage

import (
	"context"
	"maps"
	"slices"
	"strconv"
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

func currentWeekBounds(t time.Time) (start, end time.Time) {
	loc := t.Location()
	offset := (int(t.Weekday()) + 6) % 7
	start = time.Date(t.Year(), t.Month(), t.Day()-offset, 0, 0, 0, 0, loc)
	end = start.AddDate(0, 0, 6)
	return start, end
}

func (s *Storage) getEventsInInterval(ctx context.Context, start, end time.Time) ([]storage.Event, error) {
	events, err := s.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var results []storage.Event
	for _, event := range events {
		if !event.StartTime.Before(start) && !event.StartTime.After(end) {
			results = append(results, event)
		}
	}
	return results, nil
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
		return err
	}
	_, ok := s.items[idx]
	if !ok {
		return storage.ErrEventNotFound
	}
	s.items[idx] = event
	return nil
}

func (s *Storage) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx, err := strconv.Atoi(id)
	if err != nil {
		return err
	}
	_, ok := s.items[idx]
	if !ok {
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

func (s *Storage) GetEventsByDay(ctx context.Context, date time.Time) ([]storage.Event, error) {
	dateUTC := date.UTC()
	intervalStart := time.Date(dateUTC.Year(), dateUTC.Month(), dateUTC.Day(), 0, 0, 0, 0, time.UTC)
	intervalEnd := intervalStart.AddDate(0, 0, 1)

	return s.getEventsInInterval(ctx, intervalStart, intervalEnd)
}
func (s *Storage) GetEventsByWeek(ctx context.Context, date time.Time) ([]storage.Event, error) {
	dateUTC := date.UTC()
	// intervalStart, intervalEnd := currentWeekBounds(dateUTC)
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
