package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type JsonStorage struct {
	filePath string
}

func NewJsonStorage(filePath string) (*JsonStorage, error) {
	dir := filepath.Dir(filePath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, err
		}
	}

	js := &JsonStorage{filePath: filePath}
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		if err := js.writeContacts([]*Contact{}); err != nil {
			return nil, err
		}
	}
	return js, nil
}

func (s *JsonStorage) readContacts() ([]*Contact, error) {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []*Contact{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []*Contact{}, nil
	}
	var contacts []*Contact
	if err := json.Unmarshal(data, &contacts); err != nil {
		return nil, err
	}
	return contacts, nil
}

func (s *JsonStorage) writeContacts(contacts []*Contact) error {
	data, err := json.MarshalIndent(contacts, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.filePath, data, 0644)
}

func (s *JsonStorage) Add(contact *Contact) error {
	contacts, err := s.readContacts()
	if err != nil {
		return err
	}

	if len(contacts) == 0 {
		contact.ID = 1
	} else {
		lastID := 0
		for _, c := range contacts {
			if c.ID > lastID {
				lastID = c.ID
			}
		}
		contact.ID = lastID + 1
	}

	contacts = append(contacts, contact)
	return s.writeContacts(contacts)
}

func (s *JsonStorage) GetAll() ([]*Contact, error) {
	return s.readContacts()
}

func (s *JsonStorage) GetById(id int) (*Contact, error) {
	contacts, err := s.readContacts()
	if err != nil {
		return nil, err
	}

	for _, contact := range contacts {
		if contact.ID == id {
			return contact, nil
		}
	}
	return nil, ErrContactNotFound(id)
}

func (s *JsonStorage) Update(id int, newName, newEmail string) error {
	contacts, err := s.readContacts()
	if err != nil {
		return err
	}

	var found bool
	for _, contact := range contacts {
		if contact.ID == id {
			if newName != "" {
				contact.Name = newName
			}
			if newEmail != "" {
				contact.Email = newEmail
			}
			found = true
			break
		}
	}

	if !found {
		return ErrContactNotFound(id)
	}

	return s.writeContacts(contacts)
}

func (s *JsonStorage) Delete(id int) error {
	contacts, err := s.readContacts()
	if err != nil {
		return err
	}

	var indexToDelete = -1
	for i, contact := range contacts {
		if contact.ID == id {
			indexToDelete = i
			break
		}
	}

	if indexToDelete == -1 {
		return ErrContactNotFound(id)
	}

	contacts = append(contacts[:indexToDelete], contacts[indexToDelete+1:]...)
	return s.writeContacts(contacts)
}
