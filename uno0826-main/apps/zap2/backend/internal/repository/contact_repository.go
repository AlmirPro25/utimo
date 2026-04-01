package repository

import (
	"gorm.io/gorm"
	"manifest-architect/backend/internal/core"
	"manifest-architect/backend/internal/models"
)

type ContactRepository struct {
	db *gorm.DB
}

func NewContactRepository(db *gorm.DB) core.ContactRepository {
	return &ContactRepository{db: db}
}

func (r *ContactRepository) GetByID(id string) (*models.Contact, error) {
	var contact models.Contact
	if err := r.db.Where("id = ?", id).First(&contact).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &contact, nil
}

func (r *ContactRepository) GetByNumber(number string) (*models.Contact, error) {
	var contact models.Contact
	if err := r.db.Where("number = ?", number).First(&contact).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &contact, nil
}

func (r *ContactRepository) List(offset, limit int) ([]models.Contact, error) {
	var contacts []models.Contact
	if err := r.db.Offset(offset).Limit(limit).Order("last_interaction desc").Find(&contacts).Error; err != nil {
		return nil, err
	}
	return contacts, nil
}

func (r *ContactRepository) CreateOrUpdate(contact *models.Contact) error {
	return r.db.Save(contact).Error
}

func (r *ContactRepository) GetConversationHistory(contactID string) ([]models.ConversationMessage, error) {
	var messages []models.ConversationMessage
	if err := r.db.Where("contact_id = ?", contactID).Order("timestamp asc").Find(&messages).Error; err != nil {
		return nil, err
	}
	return messages, nil
}

func (r *ContactRepository) AddConversationMessage(message *models.ConversationMessage) error {
	return r.db.Create(message).Error
}
