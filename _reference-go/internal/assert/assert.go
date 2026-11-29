package assert

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"cone/internal/models"

	"github.com/PuerkitoBio/goquery"
)

// TODO: Move runtime assertions into a production-focused package and keep this package limited to test helpers.
func Unreachable(err error) {
	panic(fmt.Errorf("unreachable: %w", err))
}

type ElementFinder interface {
	Find(selector string) *goquery.Selection
}

func ElementExists(t *testing.T, root ElementFinder, selector string) *goquery.Selection {
	t.Helper()

	selection := root.Find(selector)
	if selection.Length() == 0 {
		t.Errorf("expected HTML element matching %q", selector)
	}

	return selection
}

func ElementNotExists(t *testing.T, root ElementFinder, selector string) {
	t.Helper()

	if root.Find(selector).Length() != 0 {
		t.Errorf("expected no HTML element matching %q", selector)
	}
}

func Equal[T comparable](t *testing.T, actual, expected T) {
	t.Helper()

	if actual != expected {
		t.Errorf("got: %v; want: %v", actual, expected)
	}
}

func Redirect(t *testing.T, statusCode int, header http.Header, expectedLocation string) {
	t.Helper()

	Equal(t, statusCode, http.StatusSeeOther)
	Equal(t, header.Get("Location"), expectedLocation)
}

func StringContains(t *testing.T, actual, expectedSubstring string) {
	t.Helper()

	if !strings.Contains(actual, expectedSubstring) {
		t.Errorf("got: %q; expected to contain: %q", actual, expectedSubstring)
	}
}

func StringContainsInOrder(t *testing.T, actual string, expectedSubstrings ...string) {
	t.Helper()

	remaining := actual
	for _, expectedSubstring := range expectedSubstrings {
		index := strings.Index(remaining, expectedSubstring)
		if index == -1 {
			t.Errorf("expected string to contain %q after the preceding substrings", expectedSubstring)
			return
		}
		remaining = remaining[index+len(expectedSubstring):]
	}
}

func StringNotContains(t *testing.T, actual string, unexpectedSubstring string) {
	t.Helper()

	if strings.Contains(actual, unexpectedSubstring) {
		t.Errorf("expected string not to contain: %q", unexpectedSubstring)
	}
}

func NilError(t *testing.T, actual error) {
	t.Helper()

	if actual != nil {
		t.Errorf("got: %v; expected: nil", actual)
	}
}

func UserDoesNotExist(t *testing.T, users *models.UserModel, id int64) {
	t.Helper()

	_, err := users.Get(id)
	if !errors.Is(err, models.ErrUserNotFound) {
		t.Errorf("got: %v; expected: %v", err, models.ErrUserNotFound)
	}
}

func UserExists(t *testing.T, users *models.UserModel, id int64) models.User {
	t.Helper()

	user, err := users.Get(id)
	if err != nil {
		t.Fatalf("get user %d: %v", id, err)
	}

	return user
}

func IsAuthenticated(t *testing.T, users *models.UserModel, email string, password string) {
	t.Helper()

	_, err := users.Authenticate(email, password)
	NilError(t, err)
}
