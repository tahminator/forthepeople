package domain

import (
	"github.com/tahminator/forthepeople/internal/catalog"
	"github.com/tahminator/forthepeople/internal/oauth"
)

type Resource struct {
	App      string
	URL      string
	Scopes   []oauth.Scope
	Required oauth.Scope
}

func DocumentedClients() Clients {
	apps := catalog.Apps()
	clients := make(Clients, 0, len(apps))

	for _, app := range apps {
		clients = append(clients, Client{ID: app.ID, URL: "https://" + app.ID + ".tahmid.io"})
	}

	return clients
}

func (c Client) Resources() []Resource {
	app, _ := catalog.Find(c.ID)
	resources := make([]Resource, 0, len(app.Resources))

	for _, resource := range app.Resources {
		resources = append(resources, Resource{App: c.ID, URL: c.URL + resource.Path, Scopes: resource.Scopes, Required: resource.Required})
	}

	return resources
}

func (c Client) ResourceURLs() []string {
	resources := c.Resources()
	urls := make([]string, 0, len(resources))

	for _, resource := range resources {
		urls = append(urls, resource.URL)
	}

	return urls
}

func (c Clients) Resources() []Resource {
	var resources []Resource

	for _, client := range c {
		resources = append(resources, client.Resources()...)
	}

	return resources
}

func (c Clients) Scopes() oauth.Scopes {
	var scopes oauth.Scopes

	for _, resource := range c.Resources() {
		scopes = append(scopes, resource.Scopes...)
	}

	return scopes
}

func (c Clients) ByResource(url string) (Client, bool) {
	for _, resource := range c.Resources() {
		if resource.URL == url {
			return c.Find(resource.App)
		}
	}

	return Client{}, false
}
