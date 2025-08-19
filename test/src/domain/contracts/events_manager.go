package contracts

import "test/src/domain/entity"

type EventsManager interface {
	Store(entity.EventModel) error
	Get(id string) (entity.EventModel, error)
	GetAll() ([]entity.EventModel, error)
}
