package flatten

import "testing"

func TestSingular(t *testing.T) {
	t.Parallel()

	for pl, want := range map[string]string{
		"Orders": "Order", "Entries": "Entry", "Statuses": "Status", "Addresses": "Address", "Boxes": "Box",
		"Matches": "Match", "Caches": "Cache", "Wishes": "Wish", "Movies": "Movie", "Responses": "Response",
		"Status": "Status", "Address": "Address", "Analysis": "Analysis", "Data": "Data", "Series": "Series",
		"Order": "Order", "S": "S",
	} {
		if got := singular(pl); got != want {
			t.Errorf("singular(%q) = %q, want %q", pl, got, want)
		}

		if want != pl && pl != plural(want) {
			t.Errorf("plural(%q) = %q, want %q", want, plural(want), pl)
		}
	}
}

func TestOperationNoun(t *testing.T) {
	t.Parallel()

	for opID, want := range map[string]string{
		"getUser": "User", "listPets": "Pets", "retrieve-a-page-property": "PageProperty", "get_an_order": "Order",
		"readTheDocs": "Docs", "getAPIKeys": "APIKeys", "getAnimal": "Animal", "get-a-b": "AB", "createUser": "",
		"get": "", "getter": "",
	} {
		if got := operationNoun(opID); got != want {
			t.Errorf("operationNoun(%q) = %q, want %q", opID, got, want)
		}
	}
}
