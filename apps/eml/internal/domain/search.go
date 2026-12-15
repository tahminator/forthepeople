package domain

import "time"

type Search struct {
	Text          []string
	From          []string
	To            []string
	Subject       []string
	Unread        *bool
	Starred       *bool
	HasAttachment *bool
	Role          *FolderRole
	After         *time.Time
	Before        *time.Time
}

func (s Search) Empty() bool {
	return len(s.Text) == 0 && len(s.From) == 0 && len(s.To) == 0 && len(s.Subject) == 0 &&
		s.Unread == nil && s.Starred == nil && s.HasAttachment == nil && s.Role == nil &&
		s.After == nil && s.Before == nil
}
