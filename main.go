package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

const (
	ParcelStatusRegistered = "registered"
	ParcelStatusSent       = "sent"
	ParcelStatusDelivered  = "delivered"
)

type ParcelService struct {
	store ParcelStore
}

func NewParcelService(store ParcelStore) ParcelService {
	return ParcelService{store: store}
}

func (s ParcelService) Register(client int, address string) (Parcel, error) {
	parcel := Parcel{
		Client:    client,
		Status:    ParcelStatusRegistered,
		Address:   address,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}

	number, err := s.store.Add(parcel)
	if err != nil {
		return Parcel{}, err
	}

	parcel.Number = number
	fmt.Printf("Зарегистрирована посылка № %d\n", parcel.Number)

	return parcel, nil
}

func (s ParcelService) GetByClient(client int) ([]Parcel, error) {
	return s.store.GetByClient(client)
}

func (s ParcelService) ChangeStatus(number int, nextStatus string) error {
	fmt.Printf("У посылки № %d новый статус: %s\n", number, nextStatus)
	return s.store.SetStatus(number, nextStatus)
}

func (s ParcelService) ChangeAddress(number int, address string) error {
	return s.store.SetAddress(number, address)
}

func (s ParcelService) Delete(number int) error {
	return s.store.Delete(number)
}

func main() {
	// подключение к БД
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()

	store := NewParcelStore(db)
	service := NewParcelService(store)

	// регистрация посылки
	client := 1
	address := "Псков, д. Пушкина, ул. Колотушкина, д. 5"
	p, err := service.Register(client, address)
	if err != nil {
		fmt.Println(err)
		return
	}

	// изменение адреса (в статусе registered — разрешено)
	newAddress := "Саратов, д. Верхние Зори, ул. Козлова, д. 25"
	err = service.ChangeAddress(p.Number, newAddress)
	if err != nil {
		fmt.Println(err)
		return
	}

	// получение посылок клиента
	parcels, err := service.GetByClient(client)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Список посылок клиента № %d: %+v\n", client, parcels)

	// изменение статуса
	err = service.ChangeStatus(p.Number, ParcelStatusSent)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = service.ChangeStatus(p.Number, ParcelStatusDelivered)
	if err != nil {
		fmt.Println(err)
		return
	}

	// попытка удаления после delivered: по ТЗ это запрещено.
	// В main() не считаем это "ошибкой выполнения программы", а демонстрируем бизнес-правило.
	err = service.Delete(p.Number)
	if err != nil {
		fmt.Println("Ожидаемая ошибка удаления (можно удалять только registered):", err)
	} else {
		fmt.Println("Посылка удалена")
	}
}