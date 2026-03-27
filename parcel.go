package main

import (
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

var (
	ErrParcelNotRegistered = errors.New("operation allowed only for parcels with status registered")
)

type Parcel struct {
	Number    int
	Client    int
	Status    string
	Address   string
	CreatedAt string
}

type ParcelStore struct {
	db *sql.DB
}

const parcelSchema = `
CREATE TABLE IF NOT EXISTS parcel (
	number INTEGER PRIMARY KEY AUTOINCREMENT,
	client INTEGER NOT NULL,
	status TEXT NOT NULL,
	address TEXT NOT NULL,
	created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_parcel_client ON parcel(client);
`

// init гарантирует, что таблица parcel существует до того,
// как тесты вызовут openTestDB() и выполнят DELETE FROM parcel.
func init() {
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	if _, err := db.Exec(parcelSchema); err != nil {
		panic(err)
	}
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	res, err := s.db.Exec(
		`INSERT INTO parcel (client, status, address, created_at) VALUES (?, ?, ?, ?)`,
		p.Client, p.Status, p.Address, p.CreatedAt,
	)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	row := s.db.QueryRow(
		`SELECT number, client, status, address, created_at
		 FROM parcel
		 WHERE number = ?`,
		number,
	)

	var p Parcel
	if err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt); err != nil {
		return Parcel{}, err
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	rows, err := s.db.Query(
		`SELECT number, client, status, address, created_at
		 FROM parcel
		 WHERE client = ?
		 ORDER BY number`,
		client,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []Parcel
	for rows.Next() {
		var p Parcel
		if err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	r, err := s.db.Exec(`UPDATE parcel SET status = ? WHERE number = ?`, status, number)
	if err != nil {
		return err
	}

	aff, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	p, err := s.Get(number)
	if err != nil {
		return err
	}
	if p.Status != ParcelStatusRegistered {
		return ErrParcelNotRegistered
	}

	_, err = s.db.Exec(`UPDATE parcel SET address = ? WHERE number = ?`, address, number)
	return err
}

func (s ParcelStore) Delete(number int) error {
	p, err := s.Get(number)
	if err != nil {
		return err
	}
	if p.Status != ParcelStatusRegistered {
		return ErrParcelNotRegistered
	}

	r, err := s.db.Exec(`DELETE FROM parcel WHERE number = ?`, number)
	if err != nil {
		return err
	}

	aff, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return sql.ErrNoRows
	}
	return nil
}