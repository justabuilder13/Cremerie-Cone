package main

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"cone/internal/assert"
	"cone/internal/models"
)

func TestHome(t *testing.T) {
	t.Run("without shops", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/")

		assert.Equal(t, r.StatusCode, http.StatusOK)
	})

	t.Run("page elements", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/")

		form := assert.ElementExists(t, r.Document, `form[method="get"][action="/"]`)
		assert.ElementExists(t, form, `input[name="search"]`)
		assert.ElementExists(t, form, `select[name="city_id"]`)
		assert.ElementExists(t, form, `input[name="categories"]`)
		assert.ElementExists(t, form, `select[name="sort"]`)
		assert.ElementExists(t, form, `button[type="submit"]`)
	})

	t.Run("with shops", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		bob := ts.createUser(t, "Bob")
		reviewer := ts.createUser(t, "Reviewer")

		shopA := ts.createShop(t, models.Shop{
			OwnerID:     eve.ID,
			Name:        "Shop A",
			Description: "Mango sorbet",
			Categories:  ts.categories(t, "Crème glacée", "Sorbet"),
			Images: []models.Image{
				{URL: "/first.jpg", Caption: "First image"},
				{URL: "/second.jpg", Caption: "Second image"},
			},
			Created: time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC),
		})
		shopB := ts.createShop(t, models.Shop{
			OwnerID:     bob.ID,
			Name:        "Shop B",
			Description: "Vanilla ice cream",
			Address:     models.Address{City: ts.city(t, "Ontario", "Toronto")},
			Categories:  ts.categories(t, "Crème glacée"),
			Created:     time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC),
		})
		shopC := ts.createShop(t, models.Shop{
			OwnerID:     eve.ID,
			Name:        "Shop C",
			Description: "Chocolate ice cream",
			Categories:  ts.categories(t, "Sorbet"),
			Created:     time.Date(2026, time.February, 1, 12, 0, 0, 0, time.UTC),
		})
		ts.createReview(t, shopB, reviewer, 3, "Good")
		ts.createReview(t, shopC, reviewer, 5, "Excellent")

		t.Run("shop list", func(t *testing.T) {
			r := ts.get(t, "/")

			assert.Equal(t, r.StatusCode, http.StatusOK)
			text := r.Document.Text()
			assert.StringContains(t, text, shopA.Name)
			assert.StringContains(t, text, shopB.Name)
			assert.StringContains(t, text, shopC.Name)
		})

		t.Run("shop links", func(t *testing.T) {
			r := ts.get(t, "/")

			assert.ElementExists(t, r.Document, `a[href="`+shopA.Path+`"]`)
			assert.ElementExists(t, r.Document, `a[href="`+shopB.Path+`"]`)
			assert.ElementExists(t, r.Document, `a[href="`+shopC.Path+`"]`)
		})

		t.Run("first shop image", func(t *testing.T) {
			r := ts.get(t, "/")

			assert.ElementExists(t, r.Document, `img[src="`+shopA.Images[0].URL+`"][alt="`+shopA.Images[0].Caption+`"]`)
			assert.ElementNotExists(t, r.Document, `img[src="`+shopA.Images[1].URL+`"]`)
		})

		t.Run("search by name", func(t *testing.T) {
			path := "/?" + url.Values{"search": {"SHOP B"}}.Encode()
			r := ts.get(t, path)

			assert.Equal(t, r.StatusCode, http.StatusOK)
			text := r.Document.Text()
			assert.StringContains(t, text, shopB.Name)
			assert.StringNotContains(t, text, shopA.Name)
			assert.StringNotContains(t, text, shopC.Name)
		})

		t.Run("search by description", func(t *testing.T) {
			path := "/?" + url.Values{"search": {"MANGO"}}.Encode()
			r := ts.get(t, path)

			assert.Equal(t, r.StatusCode, http.StatusOK)
			text := r.Document.Text()
			assert.StringContains(t, text, shopA.Name)
			assert.StringNotContains(t, text, shopB.Name)
			assert.StringNotContains(t, text, shopC.Name)
		})

		t.Run("search with multiple matches", func(t *testing.T) {
			path := "/?" + url.Values{"search": {"ICE CREAM"}}.Encode()
			r := ts.get(t, path)

			assert.Equal(t, r.StatusCode, http.StatusOK)
			text := r.Document.Text()
			assert.StringNotContains(t, text, shopA.Name)
			assert.StringContains(t, text, shopB.Name)
			assert.StringContains(t, text, shopC.Name)
		})

		t.Run("filter by city", func(t *testing.T) {
			cityID := strconv.FormatInt(shopB.Address.City.ID, 10)
			path := "/?" + url.Values{"city_id": {cityID}}.Encode()

			r := ts.get(t, path)

			assert.Equal(t, r.StatusCode, http.StatusOK)
			text := r.Document.Text()
			assert.StringContains(t, text, shopB.Name)
			assert.StringNotContains(t, text, shopA.Name)
			assert.StringNotContains(t, text, shopC.Name)
			assert.ElementExists(t, r.Document, `select[name="city_id"] option[value="`+cityID+`"][selected]`)
		})

		t.Run("rejects an unsupported city", func(t *testing.T) {
			path := "/?" + url.Values{"city_id": {"-1"}}.Encode()

			r := ts.get(t, path)

			assert.Equal(t, r.StatusCode, http.StatusBadRequest)
		})

		t.Run("filter by category", func(t *testing.T) {
			t.Run("one category", func(t *testing.T) {
				query := url.Values{}
				for _, c := range ts.categories(t, "Crème glacée") {
					query.Add("categories", strconv.FormatInt(c.ID, 10))
				}
				r := ts.get(t, "/?"+query.Encode())

				assert.Equal(t, r.StatusCode, http.StatusOK)
				text := r.Document.Text()
				assert.StringContains(t, text, shopA.Name)
				assert.StringContains(t, text, shopB.Name)
				assert.StringNotContains(t, text, shopC.Name)
			})

			t.Run("all selected categories", func(t *testing.T) {
				query := url.Values{}
				for _, c := range ts.categories(t, "Crème glacée", "Sorbet") {
					query.Add("categories", strconv.FormatInt(c.ID, 10))
				}
				r := ts.get(t, "/?"+query.Encode())

				assert.Equal(t, r.StatusCode, http.StatusOK)
				text := r.Document.Text()
				assert.StringContains(t, text, shopA.Name)
				assert.StringNotContains(t, text, shopB.Name)
				assert.StringNotContains(t, text, shopC.Name)
			})

			t.Run("unsupported category", func(t *testing.T) {
				path := "/?" + url.Values{"categories": {"-1"}}.Encode()

				r := ts.get(t, path)

				assert.Equal(t, r.StatusCode, http.StatusBadRequest)
			})
		})

		t.Run("sort", func(t *testing.T) {
			tests := []struct {
				name     string
				sort     string
				expected []string
			}{
				{
					name:     "by name",
					sort:     "name",
					expected: []string{shopA.Name, shopB.Name, shopC.Name},
				},
				{
					name:     "by rating",
					sort:     "rating",
					expected: []string{shopC.Name, shopB.Name, shopA.Name},
				},
				{
					name:     "by newest",
					sort:     "newest",
					expected: []string{shopB.Name, shopC.Name, shopA.Name},
				},
			}

			for _, test := range tests {
				t.Run(test.name, func(t *testing.T) {
					path := "/?" + url.Values{"sort": {test.sort}}.Encode()
					r := ts.get(t, path)

					assert.Equal(t, r.StatusCode, http.StatusOK)
					assert.StringContainsInOrder(t, r.Document.Text(), test.expected...)
				})
			}

			t.Run("unsupported value returns no matches", func(t *testing.T) {
				path := "/?" + url.Values{"sort": {"bad"}}.Encode()

				r := ts.get(t, path)

				assert.Equal(t, r.StatusCode, http.StatusOK)
				text := r.Document.Text()
				assert.StringNotContains(t, text, shopA.Name)
				assert.StringNotContains(t, text, shopB.Name)
				assert.StringNotContains(t, text, shopC.Name)
			})
		})

		t.Run("search, filter, and sort by newest", func(t *testing.T) {
			query := url.Values{
				"search": {"SHOP"},
				"sort":   {"newest"},
			}
			for _, c := range ts.categories(t, "Crème glacée") {
				query.Add("categories", strconv.FormatInt(c.ID, 10))
			}

			r := ts.get(t, "/?"+query.Encode())

			assert.Equal(t, r.StatusCode, http.StatusOK)
			text := r.Document.Text()
			assert.StringContainsInOrder(t, text, shopB.Name, shopA.Name)
			assert.StringNotContains(t, text, shopC.Name)
		})

		t.Run("search, filter, and sort by rating", func(t *testing.T) {
			query := url.Values{
				"search": {"SHOP"},
				"sort":   {"rating"},
			}
			for _, c := range ts.categories(t, "Sorbet") {
				query.Add("categories", strconv.FormatInt(c.ID, 10))
			}

			r := ts.get(t, "/?"+query.Encode())

			assert.Equal(t, r.StatusCode, http.StatusOK)
			text := r.Document.Text()
			assert.StringContainsInOrder(t, text, shopC.Name, shopA.Name)
			assert.StringNotContains(t, text, shopB.Name)
		})

		t.Run("search, city, category, and sort", func(t *testing.T) {
			otherCityShop := ts.createShop(t, models.Shop{
				OwnerID:     bob.ID,
				Name:        "Shop D",
				Description: "Raspberry sorbet",
				Address: models.Address{
					City: ts.city(t, "Ontario", "Toronto"),
				},
				Categories: ts.categories(t, "Sorbet"),
			})
			ts.createReview(t, otherCityShop, reviewer, 4, "Very good")

			query := url.Values{
				"search":  {"SHOP"},
				"city_id": {strconv.FormatInt(shopA.Address.City.ID, 10)},
				"sort":    {"rating"},
			}
			for _, c := range ts.categories(t, "Sorbet") {
				query.Add("categories", strconv.FormatInt(c.ID, 10))
			}

			r := ts.get(t, "/?"+query.Encode())

			assert.Equal(t, r.StatusCode, http.StatusOK)
			text := r.Document.Text()
			assert.StringContainsInOrder(t, text, shopC.Name, shopA.Name)
			assert.StringNotContains(t, text, shopB.Name)
			assert.StringNotContains(t, text, otherCityShop.Name)
		})
	})
}

func TestOwnedShops(t *testing.T) {
	t.Run("requires authentication", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/shops/owned")

		assert.Redirect(t, r.StatusCode, r.Header, "/login")
	})

	t.Run("lists only the authenticated user's shops", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		bob := ts.createUser(t, "Bob")
		eveShop := ts.createShop(t, models.Shop{OwnerID: eve.ID, Name: "Shop A"})
		bobShop := ts.createShop(t, models.Shop{OwnerID: bob.ID, Name: "Shop B"})
		ts.login(t, eve)

		r := ts.get(t, "/shops/owned")

		assert.Equal(t, r.StatusCode, http.StatusOK)
		text := r.Document.Text()
		assert.StringContains(t, text, eveShop.Name)
		assert.StringNotContains(t, text, bobShop.Name)
	})
}

func TestNavigation(t *testing.T) {
	t.Run("unauthenticated", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/")

		assert.ElementExists(t, r.Document, `a[href="/login"]`)
		assert.ElementExists(t, r.Document, `a[href="/register"]`)
	})

	t.Run("authenticated", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.createShop(t, models.Shop{
			OwnerID: eve.ID,
			Name:    "Shop A",
		})
		ts.login(t, eve)

		r := ts.get(t, "/")

		assert.ElementExists(t, r.Document, `a[href="/shops/owned"]`)
		assert.ElementExists(t, r.Document, `a[href="/shops/create"]`)
		assert.ElementExists(t, r.Document, `a[href="/user"]`)
		assert.ElementExists(t, r.Document, `form[action="/logout"]`)
	})
}

func TestShopCreate(t *testing.T) {
	t.Run("requires authentication", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/shops/create")

		assert.Redirect(t, r.StatusCode, r.Header, "/login")
	})

	t.Run("page elements", func(t *testing.T) {
		ts := newTestServer(t)
		user := ts.createUser(t, "Eve")
		ts.login(t, user)

		r := ts.get(t, "/shops/create")

		assert.Equal(t, r.StatusCode, http.StatusOK)
		form := assert.ElementExists(t, r.Document, `form[method="post"][action="/shops/create"]`)
		for _, selector := range []string{
			`input[name="name"]`,
			`textarea[name="description"]`,
			`input[name="street_address"]`,
			`select[name="province_id"]`,
			`select[name="city_id"]`,
			`input[name="image1_url"]`,
			`input[name="image1_caption"]`,
			`input[name="image2_url"]`,
			`input[name="image2_caption"]`,
			`input[name="image3_url"]`,
			`input[name="image3_caption"]`,
			`input[name="categories"]`,
			`button[type="submit"]`,
		} {
			assert.ElementExists(t, form, selector)
		}
	})

	t.Run("geographic options", func(t *testing.T) {
		ts := newTestServer(t)
		user := ts.createUser(t, "Eve")
		province := ts.province(t, "Québec")
		city := ts.city(t, province.Name, "Montréal")
		cityID := strconv.FormatInt(city.ID, 10)
		ts.login(t, user)

		r := ts.get(t, "/shops/create")

		form := assert.ElementExists(t, r.Document, `form[method="post"][action="/shops/create"]`)
		provinceSelect := assert.ElementExists(t, form, `select[name="province_id"]`)
		provinceOption := assert.ElementExists(t, provinceSelect, `option[value="`+province.ID+`"]`)
		assert.Equal(t, strings.TrimSpace(provinceOption.Text()), province.Name)

		citySelect := assert.ElementExists(t, form, `select[name="city_id"]`)
		cityOption := assert.ElementExists(t, citySelect, `option[value="`+cityID+`"]`)
		assert.Equal(t, strings.TrimSpace(cityOption.Text()), city.Name)
	})

	t.Run("requires address fields", func(t *testing.T) {
		ts := newTestServer(t)
		user := ts.createUser(t, "Eve")
		category := ts.categories(t, "Crème glacée")[0]
		form := url.Values{
			"name":           {"Shop A"},
			"image1_url":     {"https://ex.com/one.jpg"},
			"image1_caption": {"First image"},
			"categories": {
				strconv.FormatInt(category.ID, 10),
			},
		}
		ts.login(t, user)

		r := ts.post(t, "/shops/create", form)

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		text := r.Document.Text()
		assert.StringContains(t, text, streetAddressRequiredMsg)
		assert.StringContains(t, text, provinceRequiredMsg)
		assert.StringContains(t, text, cityRequiredMsg)
	})

	t.Run("rejects an invalid province", func(t *testing.T) {
		ts := newTestServer(t)
		user := ts.createUser(t, "Eve")
		category := ts.categories(t, "Crème glacée")[0]
		city := ts.city(t, "Québec", "Montréal")
		form := url.Values{
			"name":           {"Shop A"},
			"street_address": {"123 Test Street"},
			"province_id":    {"invalid"},
			"city_id":        {strconv.FormatInt(city.ID, 10)},
			"image1_url":     {"https://ex.com/one.jpg"},
			"image1_caption": {"First image"},
			"categories": {
				strconv.FormatInt(category.ID, 10),
			},
		}
		ts.login(t, user)

		r := ts.post(t, "/shops/create", form)

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		assert.StringContains(t, r.Document.Text(), invalidProvinceMsg)
	})

	t.Run("rejects an invalid city", func(t *testing.T) {
		ts := newTestServer(t)
		user := ts.createUser(t, "Eve")
		category := ts.categories(t, "Crème glacée")[0]
		province := ts.province(t, "Québec")
		form := url.Values{
			"name":           {"Shop A"},
			"street_address": {"123 Test Street"},
			"province_id":    {province.ID},
			"city_id":        {"-1"},
			"image1_url":     {"https://ex.com/one.jpg"},
			"image1_caption": {"First image"},
			"categories": {
				strconv.FormatInt(category.ID, 10),
			},
		}
		ts.login(t, user)

		r := ts.post(t, "/shops/create", form)

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		assert.StringContains(t, r.Document.Text(), invalidCityMsg)
	})

	t.Run("rejects a city and province mismatch", func(t *testing.T) {
		ts := newTestServer(t)
		user := ts.createUser(t, "Eve")
		province := ts.province(t, "Ontario")
		city := ts.city(t, "Québec", "Montréal")
		cityID := strconv.FormatInt(city.ID, 10)
		category := ts.categories(t, "Crème glacée")[0]
		form := url.Values{
			"name":           {"Shop A"},
			"street_address": {"123 Test Street"},
			"province_id":    {province.ID},
			"city_id":        {cityID},
			"image1_url":     {"https://ex.com/one.jpg"},
			"image1_caption": {"First image"},
			"categories": {
				strconv.FormatInt(category.ID, 10),
			},
		}
		ts.login(t, user)

		r := ts.post(t, "/shops/create", form)

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		assert.StringContains(t, r.Document.Text(), cityProvinceMismatchMsg)
		responseForm := assert.ElementExists(t, r.Document, `form[method="post"][action="/shops/create"]`)
		assert.ElementExists(t, responseForm, `input[name="street_address"][value="123 Test Street"]`)
		assert.ElementExists(t, responseForm, `select[name="province_id"] `+`option[value="`+province.ID+`"][selected]`)
		assert.ElementExists(t, responseForm, `select[name="city_id"] `+`option[value="`+cityID+`"][selected]`)
	})

	t.Run("requires at least one category", func(t *testing.T) {
		ts := newTestServer(t)
		user := ts.createUser(t, "Eve")
		ts.login(t, user)

		r := ts.post(t, "/shops/create", url.Values{
			"name":           {"Shop A"},
			"image1_url":     {"https://ex.com/one.jpg"},
			"image1_caption": {"First image"},
		})

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		assert.StringContains(t, r.Document.Text(), categoriesRequiredMsg)
	})

	t.Run("validates images", func(t *testing.T) {
		tests := []struct {
			name string
			form url.Values
		}{
			{
				name: "image is required",
				form: url.Values{"name": {"Shop A"}},
			},
			{
				name: "image URL must use HTTP or HTTPS",
				form: url.Values{
					"name":       {"Shop A"},
					"image1_url": {"not-a-url"},
				},
			},
			{
				name: "caption requires an image URL",
				form: url.Values{
					"name":           {"Shop A"},
					"image1_url":     {"https://ex.com/one.jpg"},
					"image1_caption": {"First image"},
					"image2_caption": {"Missing image"},
				},
			},
			{
				name: "image URL requires a caption",
				form: url.Values{
					"name":           {"Shop A"},
					"image1_url":     {"https://ex.com/one.jpg"},
					"image1_caption": {"First image"},
					"image2_url":     {"https://ex.com/two.jpg"},
				},
			},
		}

		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				ts := newTestServer(t)
				user := ts.createUser(t, "Eve")
				category := ts.categories(t, "Crème glacée")[0]
				test.form.Set("categories", strconv.FormatInt(category.ID, 10))
				ts.login(t, user)

				r := ts.post(t, "/shops/create", test.form)

				assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
			})
		}
	})

	t.Run("creates a shop with one image", func(t *testing.T) {
		ts := newTestServer(t)
		user := ts.createUser(t, "Eve")
		category := ts.categories(t, "Crème glacée")[0]
		city := ts.city(t, "Québec", "Montréal")
		ts.login(t, user)

		r := ts.post(t, "/shops/create", url.Values{
			"name":           {"Shop A"},
			"street_address": {"123 Test Street"},
			"province_id":    {city.Province.ID},
			"city_id":        {strconv.FormatInt(city.ID, 10)},
			"image1_url":     {"https://ex.com/one.jpg"},
			"image1_caption": {"First image"},
			"categories":     {strconv.FormatInt(category.ID, 10)},
		})

		assert.Equal(t, r.StatusCode, http.StatusSeeOther)
		shop := ts.shopFromRedirect(t, r.Header.Get("Location"))
		assert.Equal(t, shop.Address.Street, "123 Test Street")
		assert.Equal(t, shop.Address.City.ID, city.ID)
		assert.Equal(t, shop.Address.City.Name, city.Name)
		assert.Equal(t, shop.Address.City.Province.ID, city.Province.ID)
		assert.Equal(t, len(shop.Images), 1)
		assert.Equal(t, shop.Images[0].URL, "https://ex.com/one.jpg")
		assert.Equal(t, shop.Images[0].Caption, "First image")
	})

	t.Run("creates a shop with at most three images", func(t *testing.T) {
		ts := newTestServer(t)
		user := ts.createUser(t, "Eve")
		category := ts.categories(t, "Crème glacée")[0]
		city := ts.city(t, "Québec", "Montréal")
		ts.login(t, user)

		r := ts.post(t, "/shops/create", url.Values{
			"name":           {"Shop A"},
			"street_address": {"123 Test Street"},
			"province_id":    {city.Province.ID},
			"city_id":        {strconv.FormatInt(city.ID, 10)},
			"image1_url":     {"https://ex.com/one.jpg"},
			"image1_caption": {"First image"},
			"image2_url":     {"https://ex.com/two.jpg"},
			"image2_caption": {"Second image"},
			"image3_url":     {"https://ex.com/three.jpg"},
			"image3_caption": {"Third image"},
			"image4_url":     {"https://ex.com/four.jpg"},
			"categories":     {strconv.FormatInt(category.ID, 10)},
		})

		assert.Equal(t, r.StatusCode, http.StatusSeeOther)
		shop := ts.shopFromRedirect(t, r.Header.Get("Location"))
		assert.Equal(t, len(shop.Images), 3)
		assert.Equal(t, shop.Images[0].URL, "https://ex.com/one.jpg")
		assert.Equal(t, shop.Images[1].URL, "https://ex.com/two.jpg")
		assert.Equal(t, shop.Images[2].URL, "https://ex.com/three.jpg")
	})
}

func TestShopEdit(t *testing.T) {
	t.Run("populates address fields", func(t *testing.T) {
		ts := newTestServer(t)
		owner := ts.createUser(t, "Owner")
		city := ts.city(t, "Québec", "Montréal")
		cityID := strconv.FormatInt(city.ID, 10)
		shop := ts.createShop(t, models.Shop{
			OwnerID: owner.ID,
			Name:    "Shop A",
			Address: models.Address{
				Street: "456 Test Avenue",
				City:   city,
			},
		})
		ts.login(t, owner)

		r := ts.get(t, shop.Path+"/edit")

		assert.Equal(t, r.StatusCode, http.StatusOK)
		form := assert.ElementExists(t, r.Document, `form[method="post"][action="`+shop.Path+`/edit"]`)
		assert.ElementExists(t, form, `input[name="street_address"][value="456 Test Avenue"]`)
		provinceSelect := assert.ElementExists(t, form, `select[name="province_id"]`)
		assert.ElementExists(t, provinceSelect, `option[value="`+city.Province.ID+`"][selected]`)
		citySelect := assert.ElementExists(t, form, `select[name="city_id"]`)
		assert.ElementExists(t, citySelect, `option[value="`+cityID+`"][selected]`)
	})

	t.Run("populates image fields", func(t *testing.T) {
		ts := newTestServer(t)
		owner := ts.createUser(t, "Owner")
		shop := ts.createShop(t, models.Shop{
			OwnerID: owner.ID,
			Name:    "Shop A",
			Images: []models.Image{
				{URL: "https://ex.com/one.jpg", Caption: "First image"},
				{URL: "https://ex.com/two.jpg", Caption: "Second image"},
				{URL: "https://ex.com/three.jpg", Caption: "Third image"},
			},
		})
		ts.login(t, owner)

		r := ts.get(t, shop.Path+"/edit")

		assert.Equal(t, r.StatusCode, http.StatusOK)
		assert.ElementExists(t, r.Document, `input[name="image1_url"][value="https://ex.com/one.jpg"]`)
		assert.ElementExists(t, r.Document, `input[name="image1_caption"][value="First image"]`)
		assert.ElementExists(t, r.Document, `input[name="image2_url"][value="https://ex.com/two.jpg"]`)
		assert.ElementExists(t, r.Document, `input[name="image2_caption"][value="Second image"]`)
		assert.ElementExists(t, r.Document, `input[name="image3_url"][value="https://ex.com/three.jpg"]`)
		assert.ElementExists(t, r.Document, `input[name="image3_caption"][value="Third image"]`)
	})

	t.Run("requires at least one category", func(t *testing.T) {
		ts := newTestServer(t)
		owner := ts.createUser(t, "Owner")
		shop := ts.createShop(t, models.Shop{
			OwnerID:    owner.ID,
			Name:       "Shop A",
			Categories: ts.categories(t, "Crème glacée"),
			Images: []models.Image{
				{URL: "https://ex.com/one.jpg", Caption: "First image"},
			},
		})
		ts.login(t, owner)

		r := ts.post(t, shop.Path+"/edit", url.Values{
			"name":           {"Updated Shop"},
			"image1_url":     {"https://ex.com/one.jpg"},
			"image1_caption": {"First image"},
		})

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		assert.StringContains(t, r.Document.Text(), categoriesRequiredMsg)

		unchangedShop, err := ts.shops.Get(shop.ID)
		assert.NilError(t, err)
		assert.Equal(t, unchangedShop.Name, "Shop A")
		assert.Equal(t, len(unchangedShop.Categories), 1)
	})

	t.Run("updates address", func(t *testing.T) {
		ts := newTestServer(t)
		owner := ts.createUser(t, "Owner")
		shop := ts.createShop(t, models.Shop{
			OwnerID:    owner.ID,
			Name:       "Shop A",
			Categories: ts.categories(t, "Crème glacée"),
			Images: []models.Image{
				{URL: "https://ex.com/one.jpg", Caption: "First image"},
			},
		})
		city := ts.city(t, "Ontario", "Toronto")
		form := url.Values{
			"name":           {shop.Name},
			"street_address": {"789 Updated Street"},
			"province_id":    {city.Province.ID},
			"city_id":        {strconv.FormatInt(city.ID, 10)},
			"image1_url":     {shop.Images[0].URL},
			"image1_caption": {shop.Images[0].Caption},
			"categories": {
				strconv.FormatInt(shop.Categories[0].ID, 10),
			},
		}
		ts.login(t, owner)

		r := ts.post(t, shop.Path+"/edit", form)

		assert.Redirect(t, r.StatusCode, r.Header, shop.Path)
		updatedShop, err := ts.shops.Get(shop.ID)
		assert.NilError(t, err)
		assert.Equal(t, updatedShop.Address.Street, "789 Updated Street")
		assert.Equal(t, updatedShop.Address.City.ID, city.ID)
		assert.Equal(t, updatedShop.Address.City.Name, city.Name)
		assert.Equal(t, updatedShop.Address.City.Province.ID, city.Province.ID)
	})

	t.Run("replaces images", func(t *testing.T) {
		ts := newTestServer(t)
		owner := ts.createUser(t, "Owner")
		shop := ts.createShop(t, models.Shop{
			OwnerID:    owner.ID,
			Name:       "Shop A",
			Categories: ts.categories(t, "Crème glacée"),
			Images: []models.Image{
				{URL: "https://ex.com/old-one.jpg", Caption: "Old image 1"},
				{URL: "https://ex.com/old-two.jpg", Caption: "Old image 2"},
				{URL: "https://ex.com/old-three.jpg", Caption: "Old image 3"},
			},
		})
		ts.login(t, owner)

		r := ts.post(t, shop.Path+"/edit", url.Values{
			"name":           {"Updated Shop"},
			"street_address": {shop.Address.Street},
			"province_id":    {shop.Address.City.Province.ID},
			"city_id":        {strconv.FormatInt(shop.Address.City.ID, 10)},
			"image1_url":     {"https://ex.com/new-one.jpg"},
			"image1_caption": {"New image 1"},
			"image2_url":     {"https://ex.com/new-two.jpg"},
			"image2_caption": {"New image 2"},
			"categories":     {strconv.FormatInt(shop.Categories[0].ID, 10)},
		})

		assert.Redirect(t, r.StatusCode, r.Header, shop.Path)

		updatedShop, err := ts.shops.Get(shop.ID)
		assert.NilError(t, err)
		assert.Equal(t, updatedShop.Name, "Updated Shop")
		assert.Equal(t, len(updatedShop.Images), 2)
		assert.Equal(t, updatedShop.Images[0].URL, "https://ex.com/new-one.jpg")
		assert.Equal(t, updatedShop.Images[0].Caption, "New image 1")
		assert.Equal(t, updatedShop.Images[1].URL, "https://ex.com/new-two.jpg")
		assert.Equal(t, updatedShop.Images[1].Caption, "New image 2")
	})
}

func TestShopDeletePost(t *testing.T) {
	t.Run("unauthenticated", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.post(t, "/shops/1/delete", url.Values{})

		assert.Redirect(t, r.StatusCode, r.Header, "/login")
	})

	t.Run("missing shop", func(t *testing.T) {
		ts := newTestServer(t)
		owner := ts.createUser(t, "Owner")
		ts.login(t, owner)

		r := ts.post(t, "/shops/1/delete", url.Values{})

		assert.Equal(t, r.StatusCode, http.StatusNotFound)
	})

	t.Run("non-owner", func(t *testing.T) {
		ts := newTestServer(t)
		owner := ts.createUser(t, "Owner")
		other := ts.createUser(t, "Other")
		shop := ts.createShop(t, models.Shop{
			OwnerID: owner.ID,
			Name:    "Shop A",
		})
		ts.login(t, other)

		r := ts.post(t, shop.Path+"/delete", url.Values{})

		assert.Equal(t, r.StatusCode, http.StatusForbidden)
		_, err := ts.shops.Get(shop.ID)
		assert.NilError(t, err)
	})

	t.Run("owner", func(t *testing.T) {
		ts := newTestServer(t)
		owner := ts.createUser(t, "Owner")
		shop := ts.createShop(t, models.Shop{
			OwnerID: owner.ID,
			Name:    "Shop A",
		})
		ts.login(t, owner)

		r := ts.post(t, shop.Path+"/delete", url.Values{})

		assert.Redirect(t, r.StatusCode, r.Header, "/shops/owned")
		_, err := ts.shops.Get(shop.ID)
		assert.Equal(t, errors.Is(err, models.ErrShopNotFound), true)
	})
}

func TestShopDetail(t *testing.T) {
	t.Run("existing shop", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		bob := ts.createUser(t, "Bob")

		shop := ts.createShop(t, models.Shop{
			OwnerID:     eve.ID,
			Name:        "Shop A",
			Description: "Glaces artisanales faites sur place.",
			Categories:  ts.categories(t, "Crème glacée"),
			Images: []models.Image{
				{URL: "/a.jpg", Caption: "Cornets faits maison"},
				{URL: "/b.jpg", Caption: "Crème glacée artisanale"},
			},
		})
		ts.createReview(t, shop, bob, 5, "")

		r := ts.get(t, shop.Path)

		assert.Equal(t, r.StatusCode, http.StatusOK)
		text := r.Document.Text()
		assert.StringContains(t, text, shop.Name)
		assert.StringContains(t, text, shop.Description)
		assert.StringContains(t, text, shop.Categories[0].Name)
		assert.ElementExists(t, r.Document, `img[src="`+shop.Images[0].URL+`"]`)
		assert.StringContains(t, text, shop.Images[0].Caption)
		assert.ElementExists(t, r.Document, `img[src="`+shop.Images[1].URL+`"]`)
		assert.StringContains(t, text, shop.Images[1].Caption)
		assert.StringContains(t, text, bob.Name)
	})

	t.Run("not found", func(t *testing.T) {
		ts := newTestServer(t)

		tests := []struct {
			name string
			path string
		}{
			{name: "non-numeric ID", path: "/shops/x"},
			{name: "zero ID", path: "/shops/0"},
			{name: "missing shop", path: "/shops/1"},
		}

		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				r := ts.get(t, test.path)

				assert.Equal(t, r.StatusCode, http.StatusNotFound)
			})
		}
	})

	t.Run("owner can edit", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		shop := ts.createShop(t, models.Shop{OwnerID: eve.ID, Name: "Shop A"})
		ts.login(t, eve)

		r := ts.get(t, shop.Path)

		assert.ElementExists(t, r.Document, `a[href="`+shop.Path+`/edit"]`)
	})

	t.Run("non-owner cannot edit", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		shop := ts.createShop(t, models.Shop{OwnerID: eve.ID, Name: "Shop A"})
		bob := ts.createUser(t, "Bob")
		ts.login(t, bob)

		r := ts.get(t, shop.Path)

		assert.ElementNotExists(t, r.Document, `a[href="`+shop.Path+`/edit"]`)
	})

	t.Run("owner cannot review", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		shop := ts.createShop(t, models.Shop{OwnerID: eve.ID, Name: "Shop A"})
		ts.login(t, eve)

		r := ts.get(t, shop.Path)

		assert.ElementNotExists(t, r.Document, `a[href="`+shop.Path+`/reviews/create"]`)
	})

	t.Run("non-owner can review", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		shop := ts.createShop(t, models.Shop{OwnerID: eve.ID, Name: "Shop A"})
		bob := ts.createUser(t, "Bob")
		ts.login(t, bob)

		r := ts.get(t, shop.Path)

		assert.ElementExists(t, r.Document, `a[href="`+shop.Path+`/reviews/create"]`)
	})

	t.Run("previous reviewer cannot review", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		shop := ts.createShop(t, models.Shop{OwnerID: eve.ID, Name: "Shop A"})
		bob := ts.createUser(t, "Bob")
		ts.createReview(t, shop, bob, 4, "")
		ts.login(t, bob)

		r := ts.get(t, shop.Path)

		assert.ElementNotExists(t, r.Document, `a[href="`+shop.Path+`/reviews/create"]`)
	})
}

func TestFavorites(t *testing.T) {
	t.Run("requires authentication", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/shops/favorites")

		assert.Redirect(t, r.StatusCode, r.Header, "/login")
	})

	t.Run("add favorite", func(t *testing.T) {
		ts := newTestServer(t)
		owner := ts.createUser(t, "Owner")
		user := ts.createUser(t, "Eve")
		shop := ts.createShop(t, models.Shop{
			OwnerID: owner.ID,
			Name:    "Shop A",
		})
		ts.login(t, user)

		r := ts.get(t, shop.Path)
		favoriteForm := assert.ElementExists(t, r.Document, `form[action="`+shop.Path+`/favorites"]`)
		assert.StringContains(t, favoriteForm.Text(), "Ajouter aux favoris")

		r = ts.post(t, shop.Path+"/favorites", url.Values{})

		assert.Redirect(t, r.StatusCode, r.Header, shop.Path)
		assert.Equal(t, ts.users.HasFavoritedShop(user.ID, shop.ID), true)

		r = ts.get(t, shop.Path)
		favoriteForm = assert.ElementExists(t, r.Document, `form[action="`+shop.Path+`/favorites/delete"]`)
		assert.StringContains(t, favoriteForm.Text(), "Retirer des favoris")

		r = ts.get(t, "/shops/favorites")
		assert.StringContains(t, r.Document.Text(), shop.Name)
	})

	t.Run("remove favorite", func(t *testing.T) {
		ts := newTestServer(t)
		owner := ts.createUser(t, "Owner")
		user := ts.createUser(t, "Eve")
		shop := ts.createShop(t, models.Shop{
			OwnerID: owner.ID,
			Name:    "Shop A",
		})
		if err := ts.users.AddFavorite(user.ID, shop.ID); err != nil {
			t.Fatal(err)
		}
		ts.login(t, user)

		r := ts.get(t, shop.Path)
		favoriteForm := assert.ElementExists(t, r.Document, `form[action="`+shop.Path+`/favorites/delete"]`)
		assert.StringContains(t, favoriteForm.Text(), "Retirer des favoris")

		r = ts.post(t, shop.Path+"/favorites/delete", url.Values{})

		assert.Redirect(t, r.StatusCode, r.Header, shop.Path)
		assert.Equal(t, ts.users.HasFavoritedShop(user.ID, shop.ID), false)

		r = ts.get(t, shop.Path)
		favoriteForm = assert.ElementExists(t, r.Document, `form[action="`+shop.Path+`/favorites"]`)
		assert.StringContains(t, favoriteForm.Text(), "Ajouter aux favoris")

		r = ts.get(t, "/shops/favorites")
		assert.StringNotContains(t, r.Document.Text(), shop.Name)
	})

	t.Run("missing shop", func(t *testing.T) {
		ts := newTestServer(t)
		user := ts.createUser(t, "Eve")
		ts.login(t, user)

		r := ts.post(t, "/shops/1/favorites", url.Values{})

		assert.Equal(t, r.StatusCode, http.StatusNotFound)
	})
}

func TestRegister(t *testing.T) {
	t.Run("status", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/register")

		assert.Equal(t, r.StatusCode, http.StatusOK)
	})

	t.Run("page elements", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/register")

		form := assert.ElementExists(t, r.Document, `form[method="post"][action="/register"]`)
		assert.ElementExists(t, form, `input[name="email"]`)
		assert.ElementExists(t, form, `input[name="name"]`)
		assert.ElementExists(t, form, `input[name="password"]`)
		assert.ElementExists(t, form, `button[type="submit"]`)
	})
}

func TestRegisterPost(t *testing.T) {
	t.Run("invalid form", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.post(t, "/register", url.Values{})

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		text := r.Document.Text()
		assert.StringContains(t, text, nameRequiredMsg)
		assert.StringContains(t, text, emailRequiredMsg)
		assert.StringContains(t, text, passwordRequiredMsg)
	})

	t.Run("password requires an uppercase letter and a digit", func(t *testing.T) {
		tests := []struct {
			name     string
			password string
		}{
			{name: "missing uppercase letter", password: "password1"},
			{name: "missing digit", password: "Password"},
		}

		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				ts := newTestServer(t)
				form := url.Values{
					"name":     {"Eve"},
					"email":    {"eve@example.com"},
					"password": {test.password},
				}

				r := ts.post(t, "/register", form)

				assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
				assert.StringContains(t, r.Document.Text(), passwordComplexityMsg)
			})
		}
	},
	)

	t.Run("duplicate email", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		form := url.Values{
			"name":     {eve.Name},
			"email":    {eve.Email},
			"password": {"Password1"},
		}

		r := ts.post(t, "/register", form)

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		assert.StringContains(t, r.Document.Text(), duplicateEmailMsg)
	})

	t.Run("valid form", func(t *testing.T) {
		ts := newTestServer(t)
		form := url.Values{
			"name":     {"Bob"},
			"email":    {"bob@ex.com"},
			"password": {"Password1"},
		}

		r := ts.post(t, "/register", form)

		assert.Redirect(t, r.StatusCode, r.Header, "/login")

		assert.IsAuthenticated(t, ts.users, form.Get("email"), form.Get("password"))
	})
}

func TestLogin(t *testing.T) {
	t.Run("status", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/login")

		assert.Equal(t, r.StatusCode, http.StatusOK)
	})

	t.Run("page elements", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/login")

		form := assert.ElementExists(t, r.Document, `form[method="post"][action="/login"]`)
		assert.ElementExists(t, form, `input[name="email"]`)
		assert.ElementExists(t, form, `input[name="password"]`)
		assert.ElementExists(t, form, `button[type="submit"]`)
	})
}

func TestLoginPost(t *testing.T) {
	t.Run("invalid form", func(t *testing.T) {
		ts := newTestServer(t)
		form := url.Values{}

		r := ts.post(t, "/login", form)

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		text := r.Document.Text()
		assert.StringContains(t, text, emailRequiredMsg)
		assert.StringContains(t, text, passwordRequiredMsg)
	})

	t.Run("invalid credentials", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		form := url.Values{
			"email":    {eve.Email},
			"password": {"wrong-password"},
		}

		r := ts.post(t, "/login", form)

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		assert.StringContains(t, r.Document.Text(), invalidCredentialsMsg)
	})

	t.Run("valid credentials", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		form := url.Values{
			"email":    {eve.Email},
			"password": {eve.Password},
		}

		r := ts.post(t, "/login", form)

		assert.Redirect(t, r.StatusCode, r.Header, "/")

		r = ts.get(t, "/user")

		assert.Equal(t, r.StatusCode, http.StatusOK)
		assert.StringContains(t, r.Document.Text(), eve.Email)
	})
}

func TestUserDetail(t *testing.T) {
	t.Run("unauthenticated", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/user")

		assert.Redirect(t, r.StatusCode, r.Header, "/login")
	})

	t.Run("authenticated", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)

		r := ts.get(t, "/user")

		assert.Equal(t, r.StatusCode, http.StatusOK)
		text := r.Document.Text()
		assert.StringContains(t, text, eve.Email)
		assert.StringContains(t, text, eve.Name)
	})

	t.Run("page elements", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)

		r := ts.get(t, "/user")

		assert.ElementExists(t, r.Document, `a[href="/user/edit"]`)
	})
}

func TestUserEdit(t *testing.T) {
	t.Run("unauthenticated", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/user/edit")

		assert.Redirect(t, r.StatusCode, r.Header, "/login")
	})

	t.Run("authenticated", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)

		r := ts.get(t, "/user/edit")

		assert.Equal(t, r.StatusCode, http.StatusOK)
	})

	t.Run("page elements", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)

		r := ts.get(t, "/user/edit")

		form := assert.ElementExists(t, r.Document, `form[method="post"][action="/user/edit"]`)
		email := assert.ElementExists(t, form, `input[name="email"]`)
		assert.Equal(t, email.AttrOr("value", ""), eve.Email)
		name := assert.ElementExists(t, form, `input[name="name"]`)
		assert.Equal(t, name.AttrOr("value", ""), eve.Name)
		assert.ElementExists(t, form, `button[type="submit"]`)
		assert.ElementExists(t, r.Document, `a[href="/user/password"]`)
	})
}

func TestUserEditPost(t *testing.T) {
	t.Run("invalid form", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)
		form := url.Values{}

		r := ts.post(t, "/user/edit", form)

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		text := r.Document.Text()
		assert.StringContains(t, text, nameRequiredMsg)
		assert.StringContains(t, text, emailRequiredMsg)
	})

	t.Run("duplicate email", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		bob := ts.createUser(t, "Bob")
		ts.login(t, eve)
		form := url.Values{
			"name":  {eve.Name},
			"email": {bob.Email},
		}

		r := ts.post(t, "/user/edit", form)

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		assert.StringContains(t, r.Document.Text(), duplicateEmailMsg)
	})

	t.Run("valid form", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)
		form := url.Values{
			"name":  {"Eve Smith"},
			"email": {"eve.smith@ex.com"},
		}

		r := ts.post(t, "/user/edit", form)

		assert.Redirect(t, r.StatusCode, r.Header, "/user")

		user := assert.UserExists(t, ts.users, eve.ID)
		assert.Equal(t, user.Name, "Eve Smith")
		assert.Equal(t, user.Email, "eve.smith@ex.com")
	})
}

func TestUserPassword(t *testing.T) {
	t.Run("unauthenticated", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/user/password")

		assert.Redirect(t, r.StatusCode, r.Header, "/login")
	})

	t.Run("authenticated", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)

		r := ts.get(t, "/user/password")

		assert.Equal(t, r.StatusCode, http.StatusOK)
	})

	t.Run("page elements", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)

		r := ts.get(t, "/user/password")

		form := assert.ElementExists(t, r.Document, `form[method="post"][action="/user/password"]`)
		assert.ElementExists(t, form, `input[name="old_password"]`)
		assert.ElementExists(t, form, `input[name="new_password"]`)
		assert.ElementExists(t, form, `input[name="password_confirmation"]`)
		assert.ElementExists(t, form, `button[type="submit"]`)
	})
}

func TestUserPasswordPost(t *testing.T) {
	t.Run("invalid form", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)
		form := url.Values{}

		r := ts.post(t, "/user/password", form)

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		text := r.Document.Text()
		assert.StringContains(t, text, currentPasswordRequiredMsg)
		assert.StringContains(t, text, passwordRequiredMsg)
	})

	t.Run("new password requires an uppercase letter and a digit", func(t *testing.T) {
		tests := []struct {
			name     string
			password string
		}{
			{name: "missing uppercase letter", password: "password1"},
			{name: "missing digit", password: "Password"},
		}

		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				ts := newTestServer(t)
				eve := ts.createUser(t, "Eve")
				ts.login(t, eve)
				form := url.Values{
					"old_password":          {eve.Password},
					"new_password":          {test.password},
					"password_confirmation": {test.password},
				}

				r := ts.post(t, "/user/password", form)

				assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
				assert.StringContains(t, r.Document.Text(), passwordComplexityMsg)
			})
		}
	},
	)

	t.Run("incorrect current password", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)
		form := url.Values{
			"old_password":          {"wrong-password"},
			"new_password":          {"New-password123"},
			"password_confirmation": {"New-password123"},
		}

		r := ts.post(t, "/user/password", form)

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		assert.StringContains(t, r.Document.Text(), currentPasswordIncorrectMsg)
	})

	t.Run("password confirmation mismatch", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)
		form := url.Values{
			"old_password":          {eve.Password},
			"new_password":          {"New-password123"},
			"password_confirmation": {"Different-password1"},
		}

		r := ts.post(t, "/user/password", form)

		assert.Equal(t, r.StatusCode, http.StatusUnprocessableEntity)
		assert.StringContains(t, r.Document.Text(), passwordConfirmationMismatchMsg)
	})

	t.Run("valid form", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)
		form := url.Values{
			"old_password":          {eve.Password},
			"new_password":          {"New-password123"},
			"password_confirmation": {"New-password123"},
		}

		r := ts.post(t, "/user/password", form)

		assert.Redirect(t, r.StatusCode, r.Header, "/user")

		assert.IsAuthenticated(t, ts.users, eve.Email, form.Get("new_password"))
	})
}

func TestUserDelete(t *testing.T) {
	t.Run("unauthenticated", func(t *testing.T) {
		ts := newTestServer(t)

		r := ts.get(t, "/user/delete")

		assert.Redirect(t, r.StatusCode, r.Header, "/login")
	})

	t.Run("authenticated", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)

		r := ts.get(t, "/user/delete")

		assert.Equal(t, r.StatusCode, http.StatusOK)
	})

	t.Run("page elements", func(t *testing.T) {
		ts := newTestServer(t)
		eve := ts.createUser(t, "Eve")
		ts.login(t, eve)

		r := ts.get(t, "/user/delete")

		form := assert.ElementExists(t, r.Document, `form[method="post"][action="/user/delete"]`)
		assert.ElementExists(t, form, `button[type="submit"]`)
	})
}

func TestUserDeletePost(t *testing.T) {
	ts := newTestServer(t)
	eve := ts.createUser(t, "Eve")
	ts.login(t, eve)

	form := url.Values{}

	r := ts.post(t, "/user/delete", form)

	assert.Redirect(t, r.StatusCode, r.Header, "/login")

	assert.UserDoesNotExist(t, ts.users, eve.ID)
}
