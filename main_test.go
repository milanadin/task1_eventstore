package main

import (
	"testing"
	"time"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		eventType, data string
		expected        int
	}{
		{eventType: "super", data: "puper", expected: 0},
	}
	for _, tt := range tests {
		result := NewEventStore().Add(tt.eventType, tt.data)
		if result != tt.expected {
			t.Errorf("Add(%s, %s) = %d, want %d", tt.eventType, tt.data, result, tt.expected)
		}
	}
}

func TestGetAll(t *testing.T) {
	store := NewEventStore()
	tests := []struct {
		expected []Event
	}{
		{expected: []Event{}},
	}
	for _, tt := range tests {
		result := store.GetAll()
		if len(result) != len(tt.expected) {
			t.Errorf("GetAll() = %v, want %v", result, tt.expected)
			continue
		}

	}

	store.Add("super", "puper")
	tests = []struct {
		expected []Event
	}{
		{expected: []Event{{ID: 0, Type: "super", Data: "puper"}}},
	}
	for _, tt := range tests {
		result := store.GetAll()
		if result[0].ID != tt.expected[0].ID || result[0].Type != tt.expected[0].Type {
			t.Errorf("GetAll() = %v, want %v", result, tt.expected)
		}
	}

}

func TestGetByID(t *testing.T) {
	store := NewEventStore()
	store.Add("super", "puper")
	tests := []struct {
		input         int
		expectedEvent Event
		expectedBool  bool
	}{
		{input: 0, expectedBool: true, expectedEvent: Event{ID: 0, Type: "super", Data: "puper"}},
		{input: 1, expectedBool: false, expectedEvent: Event{}},
	}
	for _, tt := range tests {
		result, ok := store.GetByID(tt.input)
		if result.ID != tt.expectedEvent.ID || result.Data != tt.expectedEvent.Data || result.Type != tt.expectedEvent.Type || ok != tt.expectedBool {
			t.Errorf("GetByID(%d) = %v, %t, want %v, %t", tt.input, result, ok, tt.expectedEvent, tt.expectedBool)
		}
	}
}

func TestCount(t *testing.T) {
	store := NewEventStore()
	store.Add("super", "puper")
	store.Add("pupa", "lupa")
	tests := []struct {
		expected int
	}{
		{expected: 2},
	}
	for _, tt := range tests {
		result := store.Count()
		if result != tt.expected {
			t.Errorf("Count() = %v, want %v", result, tt.expected)
		}
	}
}

func TestGetByType(t *testing.T) {
	store := NewEventStore()
	store.Add("super", "puper")
	store.Add("super", "pupa")
	tests := []struct {
		input    string
		expected []Event
	}{
		{input: "super", expected: []Event{{ID: 0, Type: "super", Data: "puper"}, {ID: 1, Type: "super", Data: "pupa"}}},
		{input: "несуществующий", expected: []Event{}},
	}
	for _, tt := range tests {
		result := store.GetByType(tt.input)
		if len(result) != len(tt.expected) {
			t.Errorf("GetByType(%s) = %v, want %v", tt.input, result, tt.expected)
			continue
		}
		if len(result) > 0 {
			for i := range result {
				if result[i].ID != tt.expected[i].ID || result[i].Data != tt.expected[i].Data || result[i].Type != tt.expected[i].Type {
					t.Errorf("GetByType(%s) = %v, want %v", tt.input, result, tt.expected)
				}
			}
		}

	}
}

func TestGetRange(t *testing.T) {
	store := NewEventStore()
	store.Add("super", "puper")
	store.Add("super", "pupa")
	store.Add("huba", "buba")
	tests := []struct {
		startID  int
		endID    int
		expected []Event
	}{
		{startID: 0, endID: 1, expected: []Event{{ID: 0, Type: "super", Data: "puper"}, {ID: 1, Type: "super", Data: "pupa"}}},
		{startID: 3, endID: 4, expected: []Event{}},
	}
	for _, tt := range tests {
		result := store.GetRange(tt.startID, tt.endID)
		if len(result) != len(tt.expected) {
			t.Errorf("GetRange(%d, %d) = %v, want %v", tt.startID, tt.endID, result, tt.expected)
			continue
		}
		if len(result) > 0 {
			for i := range result {
				if result[i].ID != tt.expected[i].ID || result[i].Data != tt.expected[i].Data || result[i].Type != tt.expected[i].Type {
					t.Errorf("GetRange(%d, %d) = %v, want %v", tt.startID, tt.endID, result, tt.expected)
				}
			}
		}

	}
}

func TestFindAfter(t *testing.T) {
	store := NewEventStore()
	store.Add("super", "puper")
	tests := []struct {
		input    time.Time
		expected []Event
	}{
		{input: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), expected: []Event{{ID: 0, Type: "super", Data: "puper"}}},
		{input: time.Date(2050, 6, 1, 0, 0, 0, 0, time.UTC), expected: []Event{}},
	}
	for _, tt := range tests {
		result := store.FindAfter(tt.input)
		if len(result) != len(tt.expected) {
			t.Errorf("FindAfter(%v) = %v, want %v", tt.input, tt.expected, result)
			continue
		}
		if len(result) > 0 {
			for i := range result {
				if result[i].ID != tt.expected[i].ID || result[i].Data != tt.expected[i].Data || result[i].Type != tt.expected[i].Type {
					t.Errorf("FindAfter(%v) = %v, want %v", tt.input, tt.expected, result)
				}
			}
		}

	}
}

func TestFilter(t *testing.T) {
	store := NewEventStore()
	store.Add("super", "puper")
	predicate := func(e Event) bool {
		return e.Type == "super"
	}
	predicateFalse := func(e Event) bool {
		return e.Type == "несуществующий"
	}
	tests := []struct {
		input    func(Event) bool
		expected []Event
	}{
		{input: predicate, expected: []Event{{ID: 0, Type: "super", Data: "puper"}}},
		{input: predicateFalse, expected: []Event{}},
	}
	for _, tt := range tests {
		result := store.Filter(tt.input)
		if len(result) != len(tt.expected) {
			t.Errorf("Filter(%T) = %v, want %v", tt.input, tt.expected, result)
			continue
		}
		if len(result) > 0 {
			for i := range result {
				if result[i].ID != tt.expected[i].ID || result[i].Data != tt.expected[i].Data || result[i].Type != tt.expected[i].Type {
					t.Errorf("Filter(%T) = %v, want %v", tt.input, tt.expected, result)
				}
			}
		}

	}
}
