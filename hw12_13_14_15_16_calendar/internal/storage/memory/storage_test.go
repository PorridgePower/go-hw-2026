package memorystorage

import (
	"context"
	"maps"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestEventStorageAdd(t *testing.T) {
	ctx := context.Background()
	s := New()

	e := storage.Event{
		Title:     "New added event",
		UserID:    uuid.New(),
		StartTime: time.Now(),
		EndTime:   time.Now(),
	}

	assert.Equal(t, s.idx, 0, "idx was not inited as 0")

	result, err := s.Add(ctx, &e)

	assert.NoError(t, err)

	assert.Equal(t, result.ID, 1, "id was not set correctly")
	assert.Equal(t, e.Title, result.Title)
	assert.Equal(t, e.UserID, result.UserID)
	assert.Equal(t, e.StartTime, result.StartTime)
	assert.Equal(t, e.EndTime, result.EndTime)

	assert.Equal(t, s.idx, 1, "idx was not incremented correctly")
	assert.Equal(t, len(s.items), 1, "item not added")
}

func TestEventStorageDelete(t *testing.T) {
	ctx := context.Background()
	s := New()

	e := storage.Event{
		Title:     "New added event",
		UserID:    uuid.New(),
		StartTime: time.Now(),
		EndTime:   time.Now(),
	}

	event, _ := s.Add(ctx, &e)

	assert.Equal(t, len(s.items), 1)
	err := s.Delete(ctx, event.ID)
	assert.NoError(t, err)
	assert.Equal(t, len(s.items), 0, "item was not deleted ")
}

func TestEventStorageGet(t *testing.T) {
	ctx := context.Background()
	s := New()

	e := storage.Event{
		Title:     "New added event",
		UserID:    uuid.New(),
		StartTime: time.Now(),
		EndTime:   time.Now(),
	}

	event, _ := s.Add(ctx, &e)

	event_, err := s.Get(ctx, event.ID)
	assert.NoError(t, err)
	assert.Equal(t, event_, event)
}

func TestEventStorageGetAll(t *testing.T) {
	ctx := context.Background()
	s := New()

	s.Add(ctx, &storage.Event{
		Title:     "New added event 1",
		UserID:    uuid.New(),
		StartTime: time.Now(),
		EndTime:   time.Now(),
	})
	s.Add(ctx, &storage.Event{
		Title:     "New added event 2",
		UserID:    uuid.New(),
		StartTime: time.Now(),
		EndTime:   time.Now(),
	})

	events, err := s.GetAll(ctx)
	assert.NoError(t, err)
	assert.Equal(t, len(events), len(s.items))

	// Сортируем и ожидаемый срез, и результат от GetAll для стабильного сравнения
	got := slices.Collect(maps.Values(s.items))
	sort.Slice(got, func(i, j int) bool {
		return got[i].StartTime.Before(got[j].StartTime)
	})

	want := events // events already sorted by GetAll

	assert.Equal(t, want, got)
}
func TestEventStorageUpdate(t *testing.T) {
	ctx := context.Background()
	s := New()

	e := storage.Event{
		Title:     "Original title",
		UserID:    uuid.New(),
		StartTime: time.Now(),
		EndTime:   time.Now(),
	}

	added, err := s.Add(ctx, &e)
	assert.NoError(t, err)
	assert.Equal(t, added.ID, 1)

	expected := storage.Event{
		ID:        added.ID,
		Title:     "Updated title",
		UserID:    e.UserID,
		StartTime: time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 6, 15, 13, 0, 0, 0, time.UTC),
	}

	assert.NoError(t, s.Update(ctx, expected))

	got, err := s.Get(ctx, added.ID)
	assert.NoError(t, err)
	assert.Equal(t, expected, got, "event was not updated correctly")
}

func TestErrEventNotFound(t *testing.T) {
	ctx := context.Background()
	s := New()
	notFoundCases := []struct {
		name string
		fn   func(int) error
	}{
		{
			name: "get error",
			fn: func(id int) error {
				_, err := s.Get(ctx, id)
				return err
			},
		},
		{
			name: "delete error",
			fn: func(id int) error {
				return s.Delete(ctx, id)
			},
		},
		{
			name: "update error",
			fn: func(id int) error {
				return s.Update(ctx, storage.Event{ID: id, Title: "x"})
			},
		},
	}
	for _, c := range notFoundCases {
		t.Run(c.name, func(t *testing.T) {
			err := c.fn(999)
			assert.EqualError(t, err, storage.ErrEventNotFound.Error())
		})
	}
}

func TestGetEventsByRange(t *testing.T) {
	ctx := context.Background()
	s := New()
	s.Add(ctx, &storage.Event{
		ID:        1,
		Title:     "day event",
		UserID:    uuid.New(),
		StartTime: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 12, 15, 11, 0, 0, 0, time.UTC),
	})
	s.Add(ctx, &storage.Event{
		ID:        2,
		Title:     "week event",
		UserID:    uuid.New(),
		StartTime: time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 12, 16, 13, 0, 0, 0, time.UTC),
	})
	s.Add(ctx, &storage.Event{
		ID:        3,
		Title:     "week end event",
		UserID:    uuid.New(),
		StartTime: time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC),
	})
	s.Add(ctx, &storage.Event{
		ID:        4,
		Title:     "december event",
		UserID:    uuid.New(),
		StartTime: time.Date(2026, 12, 30, 23, 59, 0, 0, time.UTC),
		EndTime:   time.Date(2027, 1, 1, 0, 1, 0, 0, time.UTC),
	})
	s.Add(ctx, &storage.Event{
		ID:        5,
		Title:     "january event",
		UserID:    uuid.New(),
		StartTime: time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2027, 1, 20, 1, 0, 0, 0, time.UTC),
	})
	rangeCases := []struct {
		name        string
		fn          func(context.Context, time.Time) ([]storage.Event, error)
		queryDate   time.Time
		expectedIDs []int
	}{
		{
			name:        "day",
			fn:          s.GetEventsByDay,
			queryDate:   time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC),
			expectedIDs: []int{1},
		},
		{
			name:        "another day",
			fn:          s.GetEventsByDay,
			queryDate:   time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC),
			expectedIDs: []int{2},
		},
		{
			name:        "no events",
			fn:          s.GetEventsByDay,
			queryDate:   time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
			expectedIDs: nil,
		},
		{
			name:        "week",
			fn:          s.GetEventsByWeek,
			queryDate:   time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC),
			expectedIDs: []int{1, 2, 3},
		},
		{
			name:        "another week",
			fn:          s.GetEventsByWeek,
			queryDate:   time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC),
			expectedIDs: nil,
		},
		{
			name:        "month",
			fn:          s.GetEventsByMonth,
			queryDate:   time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC),
			expectedIDs: []int{1, 2, 3, 4},
		},
		{
			name:        "another month",
			fn:          s.GetEventsByMonth,
			queryDate:   time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
			expectedIDs: []int{4, 5},
		},
	}

	for _, c := range rangeCases {
		t.Run(c.name, func(t *testing.T) {
			events, err := c.fn(ctx, c.queryDate)
			assert.NoError(t, err)
			assert.Equal(t, len(c.expectedIDs), len(events))

			eventIDs := make([]int, 0, len(events))
			for _, e := range events {
				eventIDs = append(eventIDs, e.ID)
			}

			assert.ElementsMatch(t, c.expectedIDs, eventIDs)
		})
	}

}
