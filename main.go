package main

import (
	"fmt"
	"time"
)

type Event struct {
	ID        int
	Type      string
	Data      string
	Timestamp time.Time
}

type EventStore struct {
	Event []Event
}

func NewEventStore() *EventStore {
	newEventStore := &EventStore{}
	newEventStore.Event = make([]Event, 0, 5) //мэйк слайс в ф-ции add
	return newEventStore
}

// хотела сделать счетчик var count int
func (es *EventStore) Add(eventType string, data string) int {
	// хотела итерировать счетчик, чтобы айди начиналось с единицы
	id := len(es.Event)
	es.Event = append(es.Event, Event{ID: id, Type: eventType, Data: data, Timestamp: time.Now()})
	return id //возвращала просто длину - в айди записывались начиная с единицы

}

func (es *EventStore) GetAll() []Event {
	copiedEvent := make([]Event, len(es.Event))
	_ = copy(copiedEvent, es.Event)
	return copiedEvent // вернула оригинал а НЕ копию. подсказал гпт
}

func (es *EventStore) GetByID(id int) (Event, bool) {
	if id >= len(es.Event) {
		return Event{}, false
	} else {
		return es.Event[id], true // из-за каунт, начинающегося с единицы, возвращался только один элемент. пришлось вместо каунт в качестве айди добавлять длину слайса (подсказал гпт)
		//c len() тоже ошиблась. тк возвращала длину в ф-ции эдд, которая была > айди на 1
	}

}

func (es *EventStore) Count() int {

	return len(es.Event)
}

func (es *EventStore) GetByType(eventType string) []Event {
	sEvent := make([]Event, 0, len(es.Event))
	for _, event := range es.Event {
		if event.Type == eventType {
			sEvent = append(sEvent, event)
		}
	}
	return sEvent
}

func (es *EventStore) FindAfter(timestamp time.Time) []Event {
	sEvent := make([]Event, 0, len(es.Event))
	for _, event := range es.Event {
		if event.Timestamp.After(timestamp) {
			sEvent = append(sEvent, event)
		}
	}
	return sEvent
}

func (es *EventStore) GetRange(startID, endID int) []Event {
	sEvent := make([]Event, 0, len(es.Event))
	for _, event := range es.Event {
		if event.ID >= startID && event.ID <= endID {
			sEvent = append(sEvent, event)
		}
	}
	return sEvent
}

func (es *EventStore) Filter(predicate func(Event) bool) []Event {
	sEvent := make([]Event, 0, len(es.Event))
	for _, event := range es.Event {
		if predicate(event) {
			sEvent = append(sEvent, event)
		}
	}
	return sEvent
}

func main() {
	store := NewEventStore()

	id1 := store.Add("user.login", "user: alice")
	id2 := store.Add("user.logout", "user: alice")

	if event, ok := store.GetByID(id1); ok {
		fmt.Printf("Event %d: %s - %s at %v\n",
			event.ID, event.Type, event.Data, event.Timestamp)
	}
	if event, ok := store.GetByID(id2); ok {
		fmt.Printf("Event %d: %s - %s at %v\n",
			event.ID, event.Type, event.Data, event.Timestamp)
	}
	fmt.Printf("Total events: %d\n", store.Count())
}
