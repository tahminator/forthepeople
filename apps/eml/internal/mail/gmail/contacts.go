package gmail

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	peopleapi "google.golang.org/api/people/v1"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

const (
	contactReadMask              = "names,emailAddresses"
	directorySourceDomainProfile = "DIRECTORY_SOURCE_TYPE_DOMAIN_PROFILE"
	connectionsSortOrder         = "LAST_MODIFIED_DESCENDING"
)

type contactSource struct {
	name string
	load func() ([]*peopleapi.Person, error)
}

func (p *Provider) Contacts(ctx context.Context, account mail.Account, query string, limit int) ([]domain.Contact, error) {
	if limit <= 0 {
		return nil, nil
	}

	service, err := peopleapi.NewService(ctx, p.clientOptions(ctx, account)...)
	if err != nil {
		return nil, fmt.Errorf("create people client: %w", err)
	}

	query = strings.TrimSpace(query)
	sources := p.contactSources(ctx, service, query, int64(limit))
	batches := make([][]*peopleapi.Person, len(sources))

	var wg sync.WaitGroup

	for i, source := range sources {
		wg.Add(1)

		go func(idx int, src contactSource) {
			defer wg.Done()

			people, loadErr := src.load()
			if loadErr != nil {
				if !errors.Is(loadErr, context.Canceled) {
					slog.WarnContext(ctx, "lookup google contacts", "source", src.name, "err", loadErr)
				}

				return
			}

			batches[idx] = people
		}(i, source)
	}

	wg.Wait()

	return mergePeopleContacts(batches, limit), nil
}

func (p *Provider) contactSources(ctx context.Context, service *peopleapi.Service, query string, pageSize int64) []contactSource {
	if query != "" {
		return []contactSource{
			{
				name: "contacts_search",
				load: func() ([]*peopleapi.Person, error) {
					resp, err := service.People.SearchContacts().Context(ctx).ReadMask(contactReadMask).Query(query).PageSize(pageSize).Do()
					if err != nil || resp == nil {
						return nil, err
					}

					return searchResultPeople(resp.Results), nil
				},
			},
			{
				name: "directory_search",
				load: func() ([]*peopleapi.Person, error) {
					resp, err := service.People.SearchDirectoryPeople().Context(ctx).Sources(directorySourceDomainProfile).ReadMask(contactReadMask).Query(query).PageSize(pageSize).Do()
					if err != nil || resp == nil {
						return nil, err
					}

					return resp.People, nil
				},
			},
			{
				name: "other_contacts_search",
				load: func() ([]*peopleapi.Person, error) {
					resp, err := service.OtherContacts.Search().Context(ctx).ReadMask(contactReadMask).Query(query).PageSize(pageSize).Do()
					if err != nil || resp == nil {
						return nil, err
					}

					return searchResultPeople(resp.Results), nil
				},
			},
		}
	}

	return []contactSource{
		{
			name: "connections_list",
			load: func() ([]*peopleapi.Person, error) {
				resp, err := service.People.Connections.List("people/me").Context(ctx).PersonFields(contactReadMask).SortOrder(connectionsSortOrder).PageSize(pageSize).Do()
				if err != nil || resp == nil {
					return nil, err
				}

				return resp.Connections, nil
			},
		},
		{
			name: "directory_list",
			load: func() ([]*peopleapi.Person, error) {
				resp, err := service.People.ListDirectoryPeople().Context(ctx).Sources(directorySourceDomainProfile).ReadMask(contactReadMask).PageSize(pageSize).Do()
				if err != nil || resp == nil {
					return nil, err
				}

				return resp.People, nil
			},
		},
		{
			name: "other_contacts_list",
			load: func() ([]*peopleapi.Person, error) {
				resp, err := service.OtherContacts.List().Context(ctx).ReadMask(contactReadMask).PageSize(pageSize).Do()
				if err != nil || resp == nil {
					return nil, err
				}

				return resp.OtherContacts, nil
			},
		},
	}
}

func searchResultPeople(results []*peopleapi.SearchResult) []*peopleapi.Person {
	people := make([]*peopleapi.Person, 0, len(results))

	for _, result := range results {
		if result != nil && result.Person != nil {
			people = append(people, result.Person)
		}
	}

	return people
}

func mergePeopleContacts(batches [][]*peopleapi.Person, limit int) []domain.Contact {
	contacts := make([]domain.Contact, 0, limit)
	indexByEmail := make(map[string]int, limit)

	for _, people := range batches {
		for _, person := range people {
			if person == nil {
				continue
			}

			primaryName := personDisplayName(person)

			for _, addr := range person.EmailAddresses {
				if addr == nil {
					continue
				}

				email := strings.TrimSpace(addr.Value)
				if email == "" {
					continue
				}

				name := primaryName
				if name == "" {
					name = cleanContactName(addr.DisplayName)
				}

				key := strings.ToLower(email)

				if idx, exists := indexByEmail[key]; exists {
					if contacts[idx].Name == "" && name != "" {
						contacts[idx].Name = name
					}

					continue
				}

				if len(contacts) >= limit {
					continue
				}

				indexByEmail[key] = len(contacts)
				contacts = append(contacts, domain.Contact{Name: name, Email: email})
			}
		}
	}

	return contacts
}

func personDisplayName(person *peopleapi.Person) string {
	var fallback string

	for _, entry := range person.Names {
		if entry == nil {
			continue
		}

		name := formatPersonName(entry)
		if name == "" {
			continue
		}

		if entry.Metadata != nil && entry.Metadata.Primary {
			return name
		}

		if fallback == "" {
			fallback = name
		}
	}

	return fallback
}

func formatPersonName(entry *peopleapi.Name) string {
	if name := cleanContactName(entry.DisplayName); name != "" {
		return name
	}

	if name := cleanContactName(entry.UnstructuredName); name != "" {
		return name
	}

	return cleanContactName(strings.Join([]string{entry.GivenName, entry.MiddleName, entry.FamilyName}, " "))
}

func cleanContactName(raw string) string {
	trimmed := strings.Trim(strings.TrimSpace(raw), `"`)

	return strings.Join(strings.Fields(trimmed), " ")
}
