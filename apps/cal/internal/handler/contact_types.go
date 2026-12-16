package handler

import "github.com/tahminator/forthepeople/apps/cal/internal/domain"

type Contact struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ContactList struct {
	Items []Contact `json:"items" nullable:"false"`
}

type ContactListOutput struct {
	Body ContactList
}

type SearchContactsInput struct {
	Q string `query:"q" maxLength:"100"`
}

func newContact(contact domain.Contact) Contact {
	return Contact{Name: contact.Name, Email: contact.Email}
}
