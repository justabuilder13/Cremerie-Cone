package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"cone/internal/database"
	"cone/internal/models"

	"github.com/PuerkitoBio/goquery"
	"github.com/alexedwards/scs/v2"
)

type testUser struct {
	models.User
	Password string
}

type testShop struct {
	models.Shop
	Path string
}

type testServer struct {
	*httptest.Server
	users *models.UserModel
	shops *models.ShopModel
}

type TestResponse struct {
	StatusCode int
	Header     http.Header
	Document   *goquery.Document
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()

	dsn := "file:" + filepath.Join(t.TempDir(), "test.db") + "?_pragma=foreign_keys(1)"
	db, err := database.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})

	users := &models.UserModel{DB: db}
	shops := &models.ShopModel{DB: db}
	server := newServer(slog.New(slog.NewTextHandler(io.Discard, nil)), users, shops, "../../templates", scs.New())
	ts := httptest.NewTLSServer(server.Handler)
	t.Cleanup(ts.Close)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	ts.Client().Jar = jar
	ts.Client().CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}

	return &testServer{
		Server: ts,
		users:  users,
		shops:  shops,
	}
}

func (ts *testServer) get(t *testing.T, urlPath string) TestResponse {
	t.Helper()

	response, err := ts.Client().Get(ts.URL + urlPath)
	if err != nil {
		t.Fatal(err)
	}

	return intoTestResponse(t, response)
}

func (ts *testServer) post(t *testing.T, urlPath string, form url.Values) TestResponse {
	t.Helper()

	req, err := http.NewRequest(http.MethodPost, ts.URL+urlPath, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}

	return intoTestResponse(t, response)
}

func intoTestResponse(t *testing.T, response *http.Response) TestResponse {
	t.Helper()
	defer response.Body.Close()

	bodyBytes, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.TrimSpace(string(bodyBytes))
	document, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	return TestResponse{
		StatusCode: response.StatusCode,
		Header:     response.Header,
		Document:   document,
	}
}

func (ts *testServer) login(t *testing.T, user testUser) {
	t.Helper()

	form := url.Values{
		"email":    {user.Email},
		"password": {user.Password},
	}
	ts.post(t, "/login", form)
}

func (ts *testServer) createUser(t *testing.T, name string) testUser {
	t.Helper()

	emailName := strings.ToLower(strings.ReplaceAll(name, " ", "."))
	email := emailName + "@example.com"
	password := "password"

	if err := ts.users.Insert(name, email, password); err != nil {
		t.Fatal(err)
	}

	var id int64
	err := ts.users.DB.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}

	user, err := ts.users.Get(id)
	if err != nil {
		t.Fatal(err)
	}

	return testUser{
		User:     user,
		Password: password,
	}
}

func (ts *testServer) categories(t *testing.T, names ...string) []models.Category {
	t.Helper()

	categoriesByName := make(map[string]models.Category)
	for _, category := range ts.shops.GetAllCategories() {
		categoriesByName[category.Name] = category
	}

	categories := make([]models.Category, len(names))
	for i, name := range names {
		category, ok := categoriesByName[name]
		if !ok {
			t.Fatalf("category %q not found", name)
		}
		categories[i] = category
	}

	return categories
}

func (ts *testServer) province(t *testing.T, name string) models.Province {
	t.Helper()

	for _, province := range ts.shops.GetAllProvinces() {
		if province.Name == name {
			return province
		}
	}

	t.Fatalf("province %q not found", name)
	return models.Province{}
}

func (ts *testServer) city(t *testing.T, provinceName string, name string) models.City {
	t.Helper()

	province := ts.province(t, provinceName)
	for _, city := range ts.shops.GetAllCities() {
		if city.Province.ID == province.ID && city.Name == name {
			return city
		}
	}

	t.Fatalf("city %q not found in province %q", name, provinceName)
	return models.City{}
}

func (ts *testServer) createReview(t *testing.T, shop testShop, author testUser, rating int, text string) {
	t.Helper()

	if err := ts.shops.InsertReview(shop.ID, author.ID, rating, text); err != nil {
		t.Fatal(err)
	}
}

func (ts *testServer) shopFromRedirect(t *testing.T, location string) models.Shop {
	t.Helper()

	rawID, ok := strings.CutPrefix(location, "/shops/")
	if !ok {
		t.Fatalf("unexpected shop redirect %q", location)
	}

	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		t.Fatalf("parse shop redirect %q: %v", location, err)
	}

	shop, err := ts.shops.Get(id)
	if err != nil {
		t.Fatalf("get created shop %d: %v", id, err)
	}

	return shop
}

func (ts *testServer) createShop(t *testing.T, shop models.Shop) testShop {
	t.Helper()

	if shop.Address.Street == "" {
		shop.Address.Street = "123 Test Street"
	}
	if shop.Address.City.ID == 0 {
		shop.Address.City = ts.city(t, "Québec", "Montréal")
	}

	id, err := ts.shops.Insert(shop)
	if err != nil {
		t.Fatal(err)
	}
	if !shop.Created.IsZero() {
		_, err := ts.shops.DB.Exec("UPDATE shops SET created = ? WHERE id = ?", shop.Created, id)
		if err != nil {
			t.Fatal(err)
		}
	}

	shop, err = ts.shops.Get(id)
	if err != nil {
		t.Fatal(err)
	}

	return testShop{
		Shop: shop,
		Path: "/shops/" + strconv.FormatInt(shop.ID, 10),
	}
}
