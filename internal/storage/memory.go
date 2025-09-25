package storage

import "fmt"

type MemoryStore struct {
	contacts map[int]*Contact
	nextID   int
}

// NewMemoryStore Constructor to intstanciate new MemoryStore
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		contacts: make(map[int]*Contact),
		nextID:   1,
	}
}

func (s *MemoryStore) Add(contact *Contact) error {
	contact.ID = s.nextID
	s.contacts[contact.ID] = contact
	s.nextID++

	return nil
}

func (s *MemoryStore) GetAll() ([]*Contact, error) {
	var allContacts []*Contact

	for _, contact := range s.contacts {
		allContacts = append(allContacts, contact)
	}

	return allContacts, nil
}

func (s *MemoryStore) GetById(id int) (*Contact, error) {
	contact, ok := s.contacts[id]
	if !ok {
		return nil, fmt.Errorf("contact with id %d not found", id)
	}
	return contact, nil
}

func (s *MemoryStore) Update(id int, newName, newEmail string) error {
	contact, err := s.GetById(id)
	if err != nil {
		return fmt.Errorf("contact with id %d not found", id)
	}
	if newName != "" {
		contact.Name = newName
	}
	if newEmail != "" {
		contact.Email = newEmail
	}
	return nil
}

func (s *MemoryStore) Delete(id int) error {
	if _, ok := s.contacts[id]; !ok {
		return fmt.Errorf("contact with id %d not found", id)
	}
	delete(s.contacts, id)
	return nil
}
