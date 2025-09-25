package storage

import "fmt"

type Contact struct {
	ID    int    `gorm:"primaryKey"`
	Name  string `gorm:"not null"`
	Email string `gorm:"unique;not null"`
}

func NewContact(name, email string) (*Contact, error) {
	if name == "" || email == "" {
		return nil, fmt.Errorf("name and email cannot be empty")
	}
	return &Contact{Name: name, Email: email}, nil
}

func (c Contact) Display() {
	fmt.Printf("ID: %d | Name: %s | Email: %s\n", c.ID, c.Name, c.Email)
}

type Storer interface {
	Add(contact *Contact) error
	GetAll() ([]*Contact, error)
	GetById(id int) (*Contact, error)
	Update(id int, newName, newEmail string) error
	Delete(id int) error
}

var ErrContactNotFound = func(id int) error {
	return fmt.Errorf("contact with id %d not found", id)
}
