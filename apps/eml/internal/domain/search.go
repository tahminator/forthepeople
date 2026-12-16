package domain

import "time"

type AttachmentKind string

const (
	AttachmentKindImage    AttachmentKind = "image"
	AttachmentKindPDF      AttachmentKind = "pdf"
	AttachmentKindVideo    AttachmentKind = "video"
	AttachmentKindAudio    AttachmentKind = "audio"
	AttachmentKindDocument AttachmentKind = "document"
)

func (k AttachmentKind) Valid() bool {
	switch k {
	case AttachmentKindImage, AttachmentKindPDF, AttachmentKindVideo, AttachmentKindAudio, AttachmentKindDocument:
		return true
	}

	return false
}

type Search struct {
	Text                   []string
	ExcludeText            []string
	From                   []string
	ExcludeFrom            []string
	To                     []string
	ExcludeTo              []string
	Cc                     []string
	ExcludeCc              []string
	Subject                []string
	ExcludeSubject         []string
	Filename               []string
	ExcludeFilename        []string
	ContainsText           []string
	ExcludeContainsText    []string
	AttachmentKinds        []AttachmentKind
	ExcludeAttachmentKinds []AttachmentKind
	Unread                 *bool
	Starred                *bool
	Important              *bool
	HasAttachment          *bool
	MinSizeBytes           *int64
	MaxSizeBytes           *int64
	Role                   *FolderRole
	After                  *time.Time
	Before                 *time.Time
}

func (s Search) Empty() bool {
	return len(s.Text) == 0 && len(s.ExcludeText) == 0 &&
		len(s.From) == 0 && len(s.ExcludeFrom) == 0 &&
		len(s.To) == 0 && len(s.ExcludeTo) == 0 &&
		len(s.Cc) == 0 && len(s.ExcludeCc) == 0 &&
		len(s.Subject) == 0 && len(s.ExcludeSubject) == 0 &&
		len(s.Filename) == 0 && len(s.ExcludeFilename) == 0 &&
		len(s.ContainsText) == 0 && len(s.ExcludeContainsText) == 0 &&
		len(s.AttachmentKinds) == 0 && len(s.ExcludeAttachmentKinds) == 0 &&
		s.Unread == nil && s.Starred == nil && s.Important == nil && s.HasAttachment == nil &&
		s.MinSizeBytes == nil && s.MaxSizeBytes == nil &&
		s.Role == nil && s.After == nil && s.Before == nil
}
