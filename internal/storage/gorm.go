package storage

import (
	"errors"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type GormStorage struct {
	db *gorm.DB
}

func NewGormStorage(dsn string) (*GormStorage, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&Contact{}); err != nil {
		return nil, err
	}

	return &GormStorage{db: db}, nil
}

func (s *GormStorage) Add(contact *Contact) error {
	return s.db.Create(contact).Error
}

func (s *GormStorage) GetAll() ([]*Contact, error) {
	var contacts []*Contact
	err := s.db.Find(&contacts).Error
	return contacts, err
}

func (s *GormStorage) GetById(id int) (*Contact, error) {
	var contact Contact
	if err := s.db.First(&contact, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrContactNotFound(id)
		}
		return nil, err
	}
	return &contact, nil
}

func (s *GormStorage) Update(id int, newName, newEmail string) error {
	contact, err := s.GetById(id)
	if err != nil {
		return err
	}

	if newName != "" {
		contact.Name = newName
	}

	if newEmail != "" {
		contact.Email = newEmail
	}

	return s.db.Save(contact).Error
}

func (s *GormStorage) Delete(id int) error {
	tx := s.db.Delete(&Contact{}, id)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return ErrContactNotFound(id)
	}
	return nil
}
