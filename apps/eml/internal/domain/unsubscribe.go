package domain

type UnsubscribeMethod string

const (
	UnsubscribeOneClick UnsubscribeMethod = "one_click"
	UnsubscribeEmail    UnsubscribeMethod = "email"
	UnsubscribeLink     UnsubscribeMethod = "link"
)

func (m UnsubscribeMethod) Valid() bool {
	switch m {
	case UnsubscribeOneClick, UnsubscribeEmail, UnsubscribeLink:
		return true
	}

	return false
}

type UnsubscribeMail struct {
	Address string
	Subject string
	Body    string
}

type ListUnsubscribe struct {
	OneClickURL *string
	Mail        *UnsubscribeMail
	URL         *string
}

func (l ListUnsubscribe) Method() UnsubscribeMethod {
	switch {
	case l.OneClickURL != nil:
		return UnsubscribeOneClick
	case l.Mail != nil:
		return UnsubscribeEmail
	}

	return UnsubscribeLink
}

type UnsubscribeResult struct {
	Method    UnsubscribeMethod
	Completed bool
	Email     *string
	URL       *string
}
