package infrastructure

import (
	"errors"
	"test/src/domain/contracts"
	"test/src/domain/entity"

	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type EventsRepository struct {
	db *gorm.DB
}

func NewEventsRepository() (contracts.EventsManager, error) {

	dsn := "host=localhost user=gorm password=gorm dbname=gorm port=9920 sslmode=disable TimeZone=Asia/Shanghai"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Error(err)
		return nil, err
	}

	return &EventsRepository{
		db: db,
	}, nil
}

func (e *EventsRepository) Store(entity.EventModel) error {
	return errors.New("not implemented")
}

func (e *EventsRepository) Get(id string) (entity.EventModel, error) {
	sql := "SELECT id, title, description, start_time, end_time, created_at FROM events WHERE id = ?"

}

func (e *EventsRepository) GetAll() ([]entity.EventModel, error) {

	e.db.Find()

}
