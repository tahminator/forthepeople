package mail

import (
	"testing"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

func deref(value *string) string {
	if value == nil {
		return "<nil>"
	}

	return *value
}

func TestParseListUnsubscribe(t *testing.T) {
	tests := []struct {
		name     string
		header   string
		post     string
		oneClick string
		url      string
		mail     *domain.UnsubscribeMail
		method   domain.UnsubscribeMethod
		none     bool
	}{
		{
			name:     "one-click with mailto",
			header:   "<mailto:leave@list.example.test?subject=unsubscribe%20me>, <https://list.example.test/u?id=1>",
			post:     "List-Unsubscribe=One-Click",
			oneClick: "https://list.example.test/u?id=1",
			url:      "https://list.example.test/u?id=1",
			mail:     &domain.UnsubscribeMail{Address: "leave@list.example.test", Subject: "unsubscribe me", Body: "Unsubscribe"},
			method:   domain.UnsubscribeOneClick,
		},
		{
			name:   "https without post header is a link",
			header: "<https://list.example.test/u>",
			url:    "https://list.example.test/u",
			method: domain.UnsubscribeLink,
		},
		{
			name:     "folded whitespace inside brackets",
			header:   "<https://list.example.test/\r\n u?a=1>",
			post:     " list-unsubscribe=one-click ",
			oneClick: "https://list.example.test/u?a=1",
			url:      "https://list.example.test/u?a=1",
			method:   domain.UnsubscribeOneClick,
		},
		{
			name:   "http is never one-click",
			header: "<http://list.example.test/u>",
			post:   "List-Unsubscribe=One-Click",
			url:    "http://list.example.test/u",
			method: domain.UnsubscribeLink,
		},
		{
			name:   "mailto body keeps plus and newlines, drops control characters",
			header: "<mailto:a+b@list.example.test?body=stop+now%0Aplease%07&cc=boss@example.test>",
			mail:   &domain.UnsubscribeMail{Address: "a+b@list.example.test", Subject: "Unsubscribe", Body: "stop+now\nplease"},
			method: domain.UnsubscribeEmail,
		},
		{
			name:   "subject cannot inject headers",
			header: "<mailto:leave@list.example.test?subject=hi%0D%0ABcc:%20x@example.test>",
			mail:   &domain.UnsubscribeMail{Address: "leave@list.example.test", Subject: "hiBcc: x@example.test", Body: "Unsubscribe"},
			method: domain.UnsubscribeEmail,
		},
		{name: "several mailto recipients are refused", header: "<mailto:a@x.test,b@x.test>", none: true},
		{name: "javascript is ignored", header: "<javascript:alert(1)>", none: true},
		{name: "credentials in url are ignored", header: "<https://someone@list.example.test/u>", none: true},
		{name: "empty", header: "", none: true},
		{name: "no brackets", header: "https://list.example.test/u", none: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list := ParseListUnsubscribe(tt.header, tt.post)

			if tt.none {
				if list != nil {
					t.Fatalf("got %+v, want none", list)
				}

				return
			}

			if list == nil {
				t.Fatal("got none")
			}

			if list.Method() != tt.method || deref(list.OneClickURL) != deref(ptrOrNil(tt.oneClick)) || deref(list.URL) != deref(ptrOrNil(tt.url)) {
				t.Errorf("method %s one-click %s url %s", list.Method(), deref(list.OneClickURL), deref(list.URL))
			}

			if (list.Mail == nil) != (tt.mail == nil) || (list.Mail != nil && *list.Mail != *tt.mail) {
				t.Errorf("mail = %+v, want %+v", list.Mail, tt.mail)
			}
		})
	}
}

func ptrOrNil(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
