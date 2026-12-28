package domain

const (
	CallbackPath = "/auth/google/callback"
	EventsPath   = "/auth/events"
)

type Client struct {
	ID             string
	URL            string
	ServiceAccount string
	Google         bool
}

func (c Client) RedirectURI() string {
	return c.URL + CallbackPath
}

func (c Client) EventsURL() string {
	return c.URL + EventsPath
}

type Clients []Client

func (c Clients) Find(id string) (Client, bool) {
	for _, client := range c {
		if client.ID == id {
			return client, true
		}
	}

	return Client{}, false
}

func (c Clients) ByServiceAccount(username string) (Client, bool) {
	for _, client := range c {
		if client.ServiceAccount == username {
			return client, true
		}
	}

	return Client{}, false
}

func (c Clients) IDs() []string {
	ids := make([]string, 0, len(c))
	for _, client := range c {
		ids = append(ids, client.ID)
	}

	return ids
}
