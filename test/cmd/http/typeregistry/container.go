package typeregistry

import (
	"test/cmd/http/handlers"
	"test/src/infrastructure"
)

type Container struct {
	EventsHandler    *handlers.GetEventsHandler
	EventByIdHandler *handlers.GetEventByIdHandler
	PostEventHandler *handlers.PostEventHandler
}

func CreateContainer() *Container {

	eventsManager := infrastructure.NewEventsRepository()

	return &Container{
		EventsHandler:    handlers.NewGetEventsHandler(eventsManager),
		EventByIdHandler: handlers.NewGetEventsByIdHandler(eventsManager),
		PostEventHandler: handlers.NewPostEventHandler(eventsManager),
	}
}
