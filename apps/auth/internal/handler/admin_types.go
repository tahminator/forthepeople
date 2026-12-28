package handler

import (
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/internal/httpkit"
)

type MemberAccess struct {
	App     string `json:"app" maxLength:"40"`
	IsAdmin bool   `json:"isAdmin" doc:"Admin of this app: can manage who uses it"`
}

type Member struct {
	ID        uuid.UUID      `json:"id"`
	Email     string         `json:"email" format:"email"`
	Name      *string        `json:"name" doc:"Google profile name, null until the person signs in"`
	IsAdmin   bool           `json:"isAdmin" doc:"Global admin: manages everyone's access to every app"`
	SignedIn  bool           `json:"signedIn" doc:"Whether the person has signed in with Google; the email can only change before then"`
	Access    []MemberAccess `json:"access" nullable:"false"`
	CreatedAt time.Time      `json:"createdAt"`
}

type MemberBody struct {
	Email   string         `json:"email" format:"email" maxLength:"320"`
	IsAdmin bool           `json:"isAdmin" doc:"Only global admins can change it"`
	Access  []MemberAccess `json:"access" nullable:"false" maxItems:"20" doc:"Only apps the caller manages change; the rest are kept"`
}

type ListMembersInput struct {
	httpkit.PageParams
}

type CreateMemberInput struct {
	Body MemberBody
}

type MemberPathInput struct {
	UserID string `path:"userId" format:"uuid"`
}

type UpdateMemberInput struct {
	MemberPathInput
	Body MemberBody
}

type MemberOutput struct {
	Body Member
}

func newMember(member domain.Member) Member {
	access := make([]MemberAccess, 0, len(member.Access))
	for _, a := range member.Access {
		access = append(access, MemberAccess{App: a.App, IsAdmin: a.IsAdmin})
	}

	return Member{
		ID:        member.ID,
		Email:     member.Email,
		Name:      member.Name,
		IsAdmin:   member.IsAdmin,
		SignedIn:  member.GoogleSub != nil,
		Access:    access,
		CreatedAt: member.CreatedAt,
	}
}

func (b MemberBody) input() domain.MemberInput {
	access := make([]domain.Access, 0, len(b.Access))
	for _, a := range b.Access {
		access = append(access, domain.Access{App: a.App, IsAdmin: a.IsAdmin})
	}

	return domain.MemberInput{Email: b.Email, IsAdmin: b.IsAdmin, Access: access}
}
