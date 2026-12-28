package catalog

import "github.com/tahminator/forthepeople/internal/oauth"

const (
	CalRead       oauth.Scope = "cal:read"
	CalDraft      oauth.Scope = "cal:draft"
	CalWrite      oauth.Scope = "cal:write"
	CalEmbed      oauth.Scope = "cal:embed"
	EmlRead       oauth.Scope = "eml:read"
	EmlDraft      oauth.Scope = "eml:draft"
	EmlSend       oauth.Scope = "eml:send"
	EmlOrganize   oauth.Scope = "eml:organize"
	FinRead       oauth.Scope = "fin:read"
	FinSync       oauth.Scope = "fin:sync"
	FinWrite      oauth.Scope = "fin:write"
	SklRead       oauth.Scope = "sklcreds:read"
	MCPPath                   = "/mcp"
	CalEmbedsPath             = "/api/embeds"
)

type Resource struct {
	Path     string
	Scopes   []oauth.Scope
	Required oauth.Scope
}

type App struct {
	ID        string
	Resources []Resource
}

func (a App) Scopes() oauth.Scopes {
	var scopes oauth.Scopes

	for _, resource := range a.Resources {
		scopes = append(scopes, resource.Scopes...)
	}

	return scopes
}

func (a App) Resource(path string) (Resource, bool) {
	for _, resource := range a.Resources {
		if resource.Path == path {
			return resource, true
		}
	}

	return Resource{}, false
}

var apps = []App{
	{ID: "cal", Resources: []Resource{
		{Path: MCPPath, Scopes: []oauth.Scope{CalRead, CalDraft, CalWrite}, Required: CalRead},
		{Path: CalEmbedsPath, Scopes: []oauth.Scope{CalEmbed}, Required: CalEmbed},
	}},
	{ID: "eml", Resources: []Resource{
		{Path: MCPPath, Scopes: []oauth.Scope{EmlRead, EmlDraft, EmlSend, EmlOrganize}, Required: EmlRead},
	}},
	{ID: "fin", Resources: []Resource{
		{Path: MCPPath, Scopes: []oauth.Scope{FinRead, FinSync, FinWrite}, Required: FinRead},
	}},
	{ID: "sklcreds", Resources: []Resource{
		{Path: MCPPath, Scopes: []oauth.Scope{SklRead}, Required: SklRead},
	}},
}

func Apps() []App {
	return apps
}

func Find(id string) (App, bool) {
	for _, app := range apps {
		if app.ID == id {
			return app, true
		}
	}

	return App{}, false
}

func MustFind(id string) App {
	app, ok := Find(id)
	if !ok {
		panic("catalog: no app " + id)
	}

	return app
}
