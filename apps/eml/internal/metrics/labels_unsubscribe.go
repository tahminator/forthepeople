package metrics

type UnsubscribeMethod int

const (
	UnsubscribeOneClick UnsubscribeMethod = iota
	UnsubscribeEmail
	UnsubscribeLink
)

func (m UnsubscribeMethod) String() string {
	switch m {
	case UnsubscribeOneClick:
		return "one_click"
	case UnsubscribeEmail:
		return "email"
	case UnsubscribeLink:
		return "link"
	}

	return "unknown"
}

func allUnsubscribeMethods() []UnsubscribeMethod {
	return []UnsubscribeMethod{UnsubscribeOneClick, UnsubscribeEmail, UnsubscribeLink}
}
