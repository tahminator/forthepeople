package google

import (
	"context"
	"net/http"
	"slices"
	"testing"

	peopleapi "google.golang.org/api/people/v1"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

func TestContactsQuery(t *testing.T) {
	fake := newFakeGoogle()

	fake.handle("GET /v1/people:searchContacts", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, peopleapi.SearchResponse{
			Results: []*peopleapi.SearchResult{
				{
					Person: &peopleapi.Person{
						Names: []*peopleapi.Name{
							{DisplayName: "Other Name"},
							{DisplayName: ` "Jane Doe" `, Metadata: &peopleapi.FieldMetadata{Primary: true}},
						},
						EmailAddresses: []*peopleapi.EmailAddress{
							{Value: " jane@company.com "},
							{Value: "jane.alt@company.com"},
							{Value: "   "},
						},
					},
				},
				{
					Person: &peopleapi.Person{
						EmailAddresses: []*peopleapi.EmailAddress{
							{Value: "bob@company.com"},
						},
					},
				},
			},
		})
	})

	fake.handle("GET /v1/people:searchDirectoryPeople", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, peopleapi.SearchDirectoryPeopleResponse{
			People: []*peopleapi.Person{
				{
					Names: []*peopleapi.Name{{DisplayName: "Bob Smith"}},
					EmailAddresses: []*peopleapi.EmailAddress{
						{Value: "BOB@company.com"},
					},
				},
				{
					Names: []*peopleapi.Name{{GivenName: "Carol", FamilyName: "Lee"}},
					EmailAddresses: []*peopleapi.EmailAddress{
						{Value: "carol@company.com"},
					},
				},
			},
		})
	})

	fake.handle("GET /v1/otherContacts:search", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, peopleapi.SearchResponse{
			Results: []*peopleapi.SearchResult{
				{
					Person: &peopleapi.Person{
						Names: []*peopleapi.Name{{DisplayName: "Duplicate Jane"}},
						EmailAddresses: []*peopleapi.EmailAddress{
							{Value: "JANE@COMPANY.COM"},
						},
					},
				},
				{
					Person: &peopleapi.Person{
						EmailAddresses: []*peopleapi.EmailAddress{
							{Value: "dan@external.example", DisplayName: "Dan External"},
						},
					},
				},
			},
		})
	})

	got, err := fake.provider(t).Contacts(context.Background(), calendar.Credentials{}, "  jane  ", 10)
	if err != nil {
		t.Fatal(err)
	}

	want := []domain.Contact{
		{Name: "Jane Doe", Email: "jane@company.com"},
		{Name: "Jane Doe", Email: "jane.alt@company.com"},
		{Name: "Bob Smith", Email: "bob@company.com"},
		{Name: "Carol Lee", Email: "carol@company.com"},
		{Name: "Dan External", Email: "dan@external.example"},
	}

	if !slices.Equal(got, want) {
		t.Fatalf("contacts = %+v, want %+v", got, want)
	}

	searchCalls := fake.find(http.MethodGet, "/v1/people:searchContacts")
	if len(searchCalls) != 1 || searchCalls[0].query["query"][0] != "jane" || searchCalls[0].query["readMask"][0] != "names,emailAddresses" || searchCalls[0].query["pageSize"][0] != "10" {
		t.Errorf("searchContacts calls = %+v", searchCalls)
	}

	dirCalls := fake.find(http.MethodGet, "/v1/people:searchDirectoryPeople")
	if len(dirCalls) != 1 || dirCalls[0].query["query"][0] != "jane" || !slices.Equal(dirCalls[0].query["sources"], []string{"DIRECTORY_SOURCE_TYPE_DOMAIN_PROFILE"}) || dirCalls[0].query["readMask"][0] != "names,emailAddresses" || dirCalls[0].query["pageSize"][0] != "10" {
		t.Errorf("searchDirectoryPeople calls = %+v", dirCalls)
	}

	otherCalls := fake.find(http.MethodGet, "/v1/otherContacts:search")
	if len(otherCalls) != 1 || otherCalls[0].query["query"][0] != "jane" || otherCalls[0].query["readMask"][0] != "names,emailAddresses" || otherCalls[0].query["pageSize"][0] != "10" {
		t.Errorf("otherContacts search calls = %+v", otherCalls)
	}
}

func TestContactsEmptyQueryListsAndCapsLimit(t *testing.T) {
	fake := newFakeGoogle()

	fake.handle("GET /v1/people/me/connections", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, peopleapi.ListConnectionsResponse{
			Connections: []*peopleapi.Person{
				{
					Names:          []*peopleapi.Name{{DisplayName: "Alice"}},
					EmailAddresses: []*peopleapi.EmailAddress{{Value: "alice@example.com"}},
				},
				{
					Names:          []*peopleapi.Name{{DisplayName: "Bob"}},
					EmailAddresses: []*peopleapi.EmailAddress{{Value: "bob@example.com"}},
				},
			},
		})
	})

	fake.handle("GET /v1/people:listDirectoryPeople", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, peopleapi.ListDirectoryPeopleResponse{
			People: []*peopleapi.Person{
				{
					Names:          []*peopleapi.Name{{DisplayName: "Carol"}},
					EmailAddresses: []*peopleapi.EmailAddress{{Value: "carol@company.com"}},
				},
			},
		})
	})

	fake.handle("GET /v1/otherContacts", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, peopleapi.ListOtherContactsResponse{
			OtherContacts: []*peopleapi.Person{
				{
					Names:          []*peopleapi.Name{{DisplayName: "Dave"}},
					EmailAddresses: []*peopleapi.EmailAddress{{Value: "dave@other.example"}},
				},
			},
		})
	})

	got, err := fake.provider(t).Contacts(context.Background(), calendar.Credentials{}, "", 3)
	if err != nil {
		t.Fatal(err)
	}

	want := []domain.Contact{
		{Name: "Alice", Email: "alice@example.com"},
		{Name: "Bob", Email: "bob@example.com"},
		{Name: "Carol", Email: "carol@company.com"},
	}

	if !slices.Equal(got, want) {
		t.Fatalf("contacts = %+v, want %+v", got, want)
	}

	connCalls := fake.find(http.MethodGet, "/v1/people/me/connections")
	if len(connCalls) != 1 || connCalls[0].query["personFields"][0] != "names,emailAddresses" || connCalls[0].query["sortOrder"][0] != "LAST_MODIFIED_DESCENDING" || connCalls[0].query["pageSize"][0] != "3" {
		t.Errorf("connections calls = %+v", connCalls)
	}

	dirCalls := fake.find(http.MethodGet, "/v1/people:listDirectoryPeople")
	if len(dirCalls) != 1 || !slices.Equal(dirCalls[0].query["sources"], []string{"DIRECTORY_SOURCE_TYPE_DOMAIN_PROFILE"}) || dirCalls[0].query["readMask"][0] != "names,emailAddresses" || dirCalls[0].query["pageSize"][0] != "3" {
		t.Errorf("listDirectoryPeople calls = %+v", dirCalls)
	}

	otherCalls := fake.find(http.MethodGet, "/v1/otherContacts")
	if len(otherCalls) != 1 || otherCalls[0].query["readMask"][0] != "names,emailAddresses" || otherCalls[0].query["pageSize"][0] != "3" {
		t.Errorf("otherContacts list calls = %+v", otherCalls)
	}
}

func TestContactsIgnoresForbiddenSources(t *testing.T) {
	tests := []struct {
		name           string
		contactsStatus int
		want           []domain.Contact
	}{
		{
			name:           "directory and other contacts return 403 while contacts succeeds",
			contactsStatus: http.StatusOK,
			want:           []domain.Contact{{Name: "Alice", Email: "alice@example.com"}},
		},
		{
			name:           "all sources return 403",
			contactsStatus: http.StatusForbidden,
			want:           []domain.Contact{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeGoogle()

			fake.handle("GET /v1/people:searchContacts", func(w http.ResponseWriter, r *http.Request) {
				if tt.contactsStatus != http.StatusOK {
					writeStatus(tt.contactsStatus)(w, r)

					return
				}

				writeJSON(w, peopleapi.SearchResponse{
					Results: []*peopleapi.SearchResult{
						{
							Person: &peopleapi.Person{
								Names:          []*peopleapi.Name{{DisplayName: "Alice"}},
								EmailAddresses: []*peopleapi.EmailAddress{{Value: "alice@example.com"}},
							},
						},
					},
				})
			})
			fake.handle("GET /v1/people:searchDirectoryPeople", writeStatus(http.StatusForbidden))
			fake.handle("GET /v1/otherContacts:search", writeStatus(http.StatusForbidden))

			got, err := fake.provider(t).Contacts(context.Background(), calendar.Credentials{}, "alice", 5)
			if err != nil {
				t.Fatalf("err = %v, want nil", err)
			}

			if !slices.Equal(got, tt.want) {
				t.Fatalf("contacts = %+v, want %+v", got, tt.want)
			}
		})
	}
}
