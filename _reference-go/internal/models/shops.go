package models

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type Shop struct {
	ID            int64
	OwnerID       int64
	Name          string
	Description   string
	Address       Address
	AverageRating float64
	Categories    []Category
	Images        []Image
	Created       time.Time
}

type Address struct {
	Street string
	City   City
}

type City struct {
	ID       int64
	Name     string
	Province Province
}

type Province struct {
	ID   string
	Name string
}

type Category struct {
	ID   int64
	Name string
}

type Image struct {
	URL     string
	Caption string
}

type Review struct {
	ID      int64
	Author  string
	Text    string
	Rating  int
	Created time.Time
}

type ShopModel struct {
	DB *sql.DB
}

type Filters struct {
	Search      string
	CityID      int64
	CategoryIDs []int64
}

type SortOrder string

const (
	SortByName   SortOrder = "name"
	SortByRating SortOrder = "rating"
	SortByDate   SortOrder = "newest"
)

func (m *ShopModel) GetCityIDsByProvince(provinceID string) ([]int64, error) {
	var provinceExists bool
	err := m.DB.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM provinces WHERE id = ?)",
		provinceID,
	).Scan(&provinceExists)
	if err != nil {
		return nil, fmt.Errorf("check province %s exists: %w", provinceID, err)
	}

	if !provinceExists {
		return nil, ErrProvinceNotFound
	}

	rows, err := m.DB.Query(`
		SELECT id
		FROM cities
		WHERE province_id = ?
		ORDER BY name COLLATE NOCASE, id
	`, provinceID)
	if err != nil {
		return nil, fmt.Errorf("query city IDs for province %s: %w", provinceID, err)
	}
	defer rows.Close()

	var cityIDs []int64
	for rows.Next() {
		var cityID int64
		if err := rows.Scan(&cityID); err != nil {
			return nil, fmt.Errorf("scan city ID for province %s: %w", provinceID, err)
		}
		cityIDs = append(cityIDs, cityID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate city IDs for province %s: %w", provinceID, err)
	}

	return cityIDs, nil
}

func (m *ShopModel) All(filters Filters, order SortOrder) ([]Shop, error) {
	if filters.CityID != 0 && !recordExists(m.DB, "cities", filters.CityID) {
		return nil, ErrCityNotFound
	}
	for _, categoryID := range filters.CategoryIDs {
		if !recordExists(m.DB, "categories", categoryID) {
			return nil, ErrCategoryNotFound
		}
	}

	var orderByClause string
	switch order {
	case SortByRating:
		orderByClause = `
			ORDER BY
				COALESCE(rs.average_rating, 0) DESC,
				s.name COLLATE NOCASE,
				s.id,
				t.name COLLATE NOCASE
		`
	case SortByDate:
		orderByClause = `
			ORDER BY
				s.created DESC,
				s.name COLLATE NOCASE,
				s.id,
				t.name COLLATE NOCASE
		`
	case SortByName:
		orderByClause = `
		ORDER BY
			s.name COLLATE NOCASE,
			s.id,
			t.name COLLATE NOCASE
	`
	default:
		return nil, nil
	}

	stmt := `
		SELECT
			s.id,
			COALESCE(s.owner_user_id, 0),
			s.name,
			s.description,
			s.street_address,
			c.id,
			c.name,
			p.id,
			p.name,
			s.created,
			COALESCE(rs.average_rating, 0),
			t.id,
			t.name,
			i.url,
			i.caption
		FROM shops AS s
		INNER JOIN cities AS c ON c.id = s.city_id
		INNER JOIN provinces AS p ON p.id = c.province_id
		LEFT JOIN (
			SELECT shop_id, AVG(rating) AS average_rating
			FROM reviews
			GROUP BY shop_id
		) AS rs ON rs.shop_id = s.id
		LEFT JOIN shop_categories AS st ON st.shop_id = s.id
		LEFT JOIN categories AS t ON t.id = st.category_id
		LEFT JOIN shop_images AS i ON i.id = (
			SELECT MIN(first_image.id)
			FROM shop_images AS first_image
			WHERE first_image.shop_id = s.id
		)
		WHERE (
			? = ''
			OR s.name LIKE ? COLLATE NOCASE
			OR s.description LIKE ? COLLATE NOCASE
		)
	`

	searchPattern := "%" + filters.Search + "%"
	args := []any{filters.Search, searchPattern, searchPattern}

	if filters.CityID != 0 {
		stmt += "\n\t\t\tAND s.city_id = ?\n"
		args = append(args, filters.CityID)
	}

	if len(filters.CategoryIDs) > 0 {
		stmt += `
			AND s.id IN (
				SELECT filtered_categories.shop_id
				FROM shop_categories AS filtered_categories
				WHERE filtered_categories.category_id IN (`

		for i, categoryID := range filters.CategoryIDs {
			if i > 0 {
				stmt += ", "
			}
			stmt += "?"
			args = append(args, categoryID)
		}

		stmt += `)
				GROUP BY filtered_categories.shop_id
				HAVING COUNT(DISTINCT filtered_categories.category_id) = ?
			)
		`
		args = append(args, len(filters.CategoryIDs))
	}

	stmt += orderByClause

	rows, err := m.DB.Query(stmt, args...)
	if err != nil {
		panic(fmt.Errorf("query shops: %w", err))
	}

	return intoShops(rows), nil
}

func (m *ShopModel) Owned(userID int64) []Shop {
	rows, err := m.DB.Query(`
		SELECT
			s.id,
			COALESCE(s.owner_user_id, 0),
			s.name,
			s.description,
			s.street_address,
			c.id,
			c.name,
			p.id,
			p.name,
			s.created,
			COALESCE(rs.average_rating, 0),
			t.id,
			t.name,
			i.url,
			i.caption
		FROM shops AS s
		INNER JOIN cities AS c ON c.id = s.city_id
		INNER JOIN provinces AS p ON p.id = c.province_id
		LEFT JOIN (
			SELECT shop_id, AVG(rating) AS average_rating
			FROM reviews
			GROUP BY shop_id
		) AS rs ON rs.shop_id = s.id
		LEFT JOIN shop_categories AS st ON st.shop_id = s.id
		LEFT JOIN categories AS t ON t.id = st.category_id
		LEFT JOIN shop_images AS i ON i.id = (
			SELECT MIN(first_image.id)
			FROM shop_images AS first_image
			WHERE first_image.shop_id = s.id
		)
		WHERE s.owner_user_id = ?
		ORDER BY
			s.name COLLATE NOCASE,
			s.id,
			t.name COLLATE NOCASE
	`, userID)
	if err != nil {
		panic(fmt.Errorf("query shops owned by user %d: %w", userID, err))
	}

	return intoShops(rows)
}

func (m *ShopModel) Favorites(userID int64) []Shop {
	rows, err := m.DB.Query(`
		SELECT
			s.id,
			COALESCE(s.owner_user_id, 0),
			s.name,
			s.description,
			s.street_address,
			c.id,
			c.name,
			p.id,
			p.name,
			s.created,
			COALESCE(rs.average_rating, 0),
			t.id,
			t.name,
			i.url,
			i.caption
		FROM favorites AS f
		INNER JOIN shops AS s ON s.id = f.shop_id
		INNER JOIN cities AS c ON c.id = s.city_id
		INNER JOIN provinces AS p ON p.id = c.province_id
		LEFT JOIN (
			SELECT shop_id, AVG(rating) AS average_rating
			FROM reviews
			GROUP BY shop_id
		) AS rs ON rs.shop_id = s.id
		LEFT JOIN shop_categories AS st ON st.shop_id = s.id
		LEFT JOIN categories AS t ON t.id = st.category_id
		LEFT JOIN shop_images AS i ON i.id = (
			SELECT MIN(first_image.id)
			FROM shop_images AS first_image
			WHERE first_image.shop_id = s.id
		)
		WHERE f.user_id = ?
		ORDER BY
			s.name COLLATE NOCASE,
			s.id,
			t.name COLLATE NOCASE
	`, userID)
	if err != nil {
		panic(fmt.Errorf("query favorite shops for user %d: %w", userID, err))
	}

	return intoShops(rows)
}

func intoShops(rows *sql.Rows) []Shop {
	defer rows.Close()

	var shops []Shop

	for rows.Next() {
		var (
			shop         Shop
			categoryID   sql.NullInt64
			categoryName sql.NullString
			imageURL     sql.NullString
			imageCaption sql.NullString
		)

		if err := rows.Scan(&shop.ID, &shop.OwnerID, &shop.Name, &shop.Description, &shop.Address.Street, &shop.Address.City.ID, &shop.Address.City.Name, &shop.Address.City.Province.ID, &shop.Address.City.Province.Name, &shop.Created, &shop.AverageRating, &categoryID, &categoryName, &imageURL, &imageCaption); err != nil {
			panic(fmt.Errorf("scan shop: %w", err))
		}

		if len(shops) == 0 || shops[len(shops)-1].ID != shop.ID {
			if imageURL.Valid {
				shop.Images = append(shop.Images, Image{URL: imageURL.String, Caption: imageCaption.String})
			}
			shops = append(shops, shop)
		}

		if categoryID.Valid {
			shops[len(shops)-1].Categories = append(shops[len(shops)-1].Categories, Category{ID: categoryID.Int64, Name: categoryName.String})
		}
	}

	if err := rows.Err(); err != nil {
		panic(fmt.Errorf("iterate shops: %w", err))
	}

	return shops
}

func (m *ShopModel) GetAllProvinces() []Province {
	rows, err := m.DB.Query(`
		SELECT id, name
		FROM provinces
		ORDER BY name COLLATE NOCASE
	`)
	if err != nil {
		panic(fmt.Errorf("query provinces: %w", err))
	}
	defer rows.Close()

	var provinces []Province

	for rows.Next() {
		var province Province

		if err := rows.Scan(&province.ID, &province.Name); err != nil {
			panic(fmt.Errorf("scan province: %w", err))
		}

		provinces = append(provinces, province)
	}

	if err := rows.Err(); err != nil {
		panic(fmt.Errorf("iterate provinces: %w", err))
	}

	return provinces
}

func (m *ShopModel) GetAllCities() []City {
	rows, err := m.DB.Query(`
		SELECT c.id, c.name, p.id, p.name
		FROM cities AS c
		INNER JOIN provinces AS p ON p.id = c.province_id
		ORDER BY c.name COLLATE NOCASE, c.id
	`)
	if err != nil {
		panic(fmt.Errorf("query cities: %w", err))
	}
	defer rows.Close()

	var cities []City

	for rows.Next() {
		var city City

		if err := rows.Scan(&city.ID, &city.Name, &city.Province.ID, &city.Province.Name); err != nil {
			panic(fmt.Errorf("scan city: %w", err))
		}

		cities = append(cities, city)
	}

	if err := rows.Err(); err != nil {
		panic(fmt.Errorf("iterate cities: %w", err))
	}

	return cities
}

func (m *ShopModel) GetAllCategories() []Category {
	rows, err := m.DB.Query(`SELECT id, name FROM categories ORDER BY name`)
	if err != nil {
		panic(fmt.Errorf("query categories: %w", err))
	}
	defer rows.Close()

	var categories []Category

	for rows.Next() {
		var category Category

		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			panic(fmt.Errorf("scan category: %w", err))
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		panic(fmt.Errorf("iterate categories: %w", err))
	}

	return categories
}

func validateCityProvince(tx *sql.Tx, city City) error {
	var provinceExists bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM provinces WHERE id = ?)", city.Province.ID).Scan(&provinceExists); err != nil {
		panic(fmt.Errorf("check province %s exists: %w", city.Province.ID, err))
	}
	if !provinceExists {
		return ErrProvinceNotFound
	}

	var provinceID string
	if err := tx.QueryRow("SELECT province_id FROM cities WHERE id = ?", city.ID).Scan(&provinceID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCityNotFound
		}
		panic(fmt.Errorf("query province for city %d: %w", city.ID, err))
	}
	if provinceID != city.Province.ID {
		return ErrCityProvinceMismatch
	}
	return nil
}

func (m *ShopModel) Insert(shop Shop) (shopID int64, err error) {
	tx, err := m.DB.Begin()
	if err != nil {
		panic(fmt.Errorf("begin shop transaction: %w", err))
	}
	defer tx.Rollback()

	if !recordExists(tx, "users", shop.OwnerID) {
		return 0, ErrUserNotFound
	}
	if err := validateCityProvince(tx, shop.Address.City); err != nil {
		return 0, err
	}
	for _, category := range shop.Categories {
		if !recordExists(tx, "categories", category.ID) {
			return 0, ErrCategoryNotFound
		}
	}

	stmt := `
		INSERT INTO shops (
			owner_user_id,
			name,
			description,
			street_address,
			city_id,
			created
		)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`

	result, err := tx.Exec(stmt, shop.OwnerID, shop.Name, shop.Description, shop.Address.Street, shop.Address.City.ID)
	if err != nil {
		panic(fmt.Errorf("insert shop: %w", err))
	}

	shopID, err = result.LastInsertId()
	if err != nil {
		panic(fmt.Errorf("get inserted shop ID: %w", err))
	}

	stmt = `
		INSERT INTO shop_categories (shop_id, category_id)
		VALUES (?, ?)
	`

	for _, category := range shop.Categories {
		if _, err := tx.Exec(stmt, shopID, category.ID); err != nil {
			panic(fmt.Errorf("associate category %d: %w", category.ID, err))
		}
	}

	stmt = `
		INSERT INTO shop_images (shop_id, url, caption)
		VALUES (?, ?, ?)
	`

	for i, image := range shop.Images {
		if _, err := tx.Exec(stmt, shopID, image.URL, image.Caption); err != nil {
			panic(fmt.Errorf("insert shop image %d: %w", i+1, err))
		}
	}

	if err := tx.Commit(); err != nil {
		panic(fmt.Errorf("commit shop transaction: %w", err))
	}

	return shopID, nil
}

func (m *ShopModel) Update(shop Shop) error {
	tx, err := m.DB.Begin()
	if err != nil {
		panic(fmt.Errorf("begin update shop %d transaction: %w", shop.ID, err))
	}
	defer tx.Rollback()

	if err := validateCityProvince(tx, shop.Address.City); err != nil {
		return err
	}
	for _, category := range shop.Categories {
		if !recordExists(tx, "categories", category.ID) {
			return ErrCategoryNotFound
		}
	}

	result, err := tx.Exec(`
		UPDATE shops
		SET name = ?, description = ?, street_address = ?, city_id = ?
		WHERE id = ?
	`, shop.Name, shop.Description, shop.Address.Street, shop.Address.City.ID, shop.ID)
	if err != nil {
		panic(fmt.Errorf("update shop %d: %w", shop.ID, err))
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		panic(fmt.Errorf("get updated shop %d row count: %w", shop.ID, err))
	}
	if rowsAffected == 0 {
		return ErrShopNotFound
	}

	if _, err := tx.Exec("DELETE FROM shop_categories WHERE shop_id = ?", shop.ID); err != nil {
		panic(fmt.Errorf("delete categories for shop %d: %w", shop.ID, err))
	}

	stmt := `
		INSERT INTO shop_categories (shop_id, category_id)
		VALUES (?, ?)
	`
	for _, category := range shop.Categories {
		if _, err := tx.Exec(stmt, shop.ID, category.ID); err != nil {
			panic(fmt.Errorf("associate category %d with shop %d: %w", category.ID, shop.ID, err))
		}
	}

	if _, err := tx.Exec("DELETE FROM shop_images WHERE shop_id = ?", shop.ID); err != nil {
		panic(fmt.Errorf("delete images for shop %d: %w", shop.ID, err))
	}

	stmt = `
		INSERT INTO shop_images (shop_id, url, caption)
		VALUES (?, ?, ?)
	`
	for i, image := range shop.Images {
		if _, err := tx.Exec(stmt, shop.ID, image.URL, image.Caption); err != nil {
			panic(fmt.Errorf("insert image %d for shop %d: %w", i+1, shop.ID, err))
		}
	}

	if err := tx.Commit(); err != nil {
		panic(fmt.Errorf("commit update shop %d transaction: %w", shop.ID, err))
	}

	return nil
}

func (m *ShopModel) Delete(id, actingUserID int64) error {
	tx, err := m.DB.Begin()
	if err != nil {
		panic(fmt.Errorf("begin delete shop %d transaction: %w", id, err))
	}
	defer tx.Rollback()

	var ownerUserID sql.NullInt64
	err = tx.QueryRow("SELECT owner_user_id FROM shops WHERE id = ?", id).Scan(&ownerUserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrShopNotFound
		}
		panic(fmt.Errorf("query owner of shop %d for deletion: %w", id, err))
	}
	if !ownerUserID.Valid || ownerUserID.Int64 != actingUserID {
		return ErrShopNotOwned
	}

	result, err := tx.Exec("DELETE FROM shops WHERE id = ?", id)
	if err != nil {
		panic(fmt.Errorf("delete shop %d: %w", id, err))
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		panic(fmt.Errorf("get deleted shop %d row count: %w", id, err))
	}
	if rowsAffected == 0 {
		return ErrShopNotFound
	}

	if err := tx.Commit(); err != nil {
		panic(fmt.Errorf("commit delete shop %d transaction: %w", id, err))
	}

	return nil
}

func (m *ShopModel) InsertReview(shopID int64, userID int64, rating int, text string) error {
	tx, err := m.DB.Begin()
	if err != nil {
		panic(fmt.Errorf("begin review transaction for shop %d: %w", shopID, err))
	}
	defer tx.Rollback()

	var ownerUserID sql.NullInt64
	err = tx.QueryRow("SELECT owner_user_id FROM shops WHERE id = ?", shopID).Scan(&ownerUserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrShopNotFound
		}
		panic(fmt.Errorf("query owner of shop %d for review: %w", shopID, err))
	}
	if !recordExists(tx, "users", userID) {
		return ErrUserNotFound
	}
	if ownerUserID.Valid && ownerUserID.Int64 == userID {
		return ErrShopOwnerReview
	}

	_, err = tx.Exec(`
		INSERT INTO reviews (shop_id, user_id, rating, text, created)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, shopID, userID, rating, text)
	if err != nil {
		var sqliteError *sqlite.Error
		if errors.As(err, &sqliteError) && sqliteError.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return ErrDuplicateReview
		}
		panic(fmt.Errorf("insert review for shop %d: %w", shopID, err))
	}

	if err := tx.Commit(); err != nil {
		panic(fmt.Errorf("commit review transaction for shop %d: %w", shopID, err))
	}

	return nil
}

func (m *ShopModel) GetReviews(shopID int64) []Review {
	rows, err := m.DB.Query(`
		SELECT r.id, u.name, r.text, r.rating, r.created
		FROM reviews AS r
		INNER JOIN users AS u ON u.id = r.user_id
		WHERE r.shop_id = ?
		ORDER BY r.created DESC
	`, shopID)
	if err != nil {
		panic(fmt.Errorf("query reviews for shop %d: %w", shopID, err))
	}
	defer rows.Close()

	var reviews []Review

	for rows.Next() {
		var review Review

		err := rows.Scan(&review.ID, &review.Author, &review.Text, &review.Rating, &review.Created)
		if err != nil {
			panic(fmt.Errorf("scan review for shop %d: %w", shopID, err))
		}

		reviews = append(reviews, review)
	}

	if err := rows.Err(); err != nil {
		panic(fmt.Errorf("iterate reviews for shop %d: %w", shopID, err))
	}

	return reviews
}

func (m *ShopModel) Get(id int64) (Shop, error) {
	tx, err := m.DB.Begin()
	if err != nil {
		panic(fmt.Errorf("begin get shop transaction: %w", err))
	}
	defer tx.Rollback()

	stmt := `
		SELECT
			s.id,
			COALESCE(s.owner_user_id, 0),
			s.name,
			s.description,
			s.street_address,
			c.id,
			c.name,
			p.id,
			p.name,
			s.created,
			COALESCE(AVG(r.rating), 0)
		FROM shops AS s
		INNER JOIN cities AS c ON c.id = s.city_id
		INNER JOIN provinces AS p ON p.id = c.province_id
		LEFT JOIN reviews AS r ON r.shop_id = s.id
		WHERE s.id = ?
		GROUP BY s.id
	`

	var shop Shop

	err = tx.QueryRow(stmt, id).Scan(&shop.ID, &shop.OwnerID, &shop.Name, &shop.Description, &shop.Address.Street, &shop.Address.City.ID, &shop.Address.City.Name, &shop.Address.City.Province.ID, &shop.Address.City.Province.Name, &shop.Created, &shop.AverageRating)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Shop{}, ErrShopNotFound
		}
		panic(fmt.Errorf("query shop %d: %w", id, err))
	}

	stmt = `
		SELECT categories.id, categories.name
		FROM categories
		INNER JOIN shop_categories ON shop_categories.category_id = categories.id
		WHERE shop_categories.shop_id = ?
		ORDER BY categories.name
	`

	rows, err := tx.Query(stmt, id)
	if err != nil {
		panic(fmt.Errorf("query categories for shop %d: %w", id, err))
	}
	defer rows.Close()

	for rows.Next() {
		var category Category

		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			panic(fmt.Errorf("scan category for shop %d: %w", id, err))
		}

		shop.Categories = append(shop.Categories, category)
	}

	if err := rows.Err(); err != nil {
		panic(fmt.Errorf("iterate categories for shop %d: %w", id, err))
	}
	if err := rows.Close(); err != nil {
		panic(fmt.Errorf("close categories for shop %d: %w", id, err))
	}

	stmt = `
		SELECT url, caption
		FROM shop_images
		WHERE shop_id = ?
		ORDER BY id
	`

	rows, err = tx.Query(stmt, id)
	if err != nil {
		panic(fmt.Errorf("query images for shop %d: %w", id, err))
	}
	defer rows.Close()

	for rows.Next() {
		var image Image

		if err := rows.Scan(&image.URL, &image.Caption); err != nil {
			panic(fmt.Errorf("scan image for shop %d: %w", id, err))
		}

		shop.Images = append(shop.Images, image)
	}

	if err := rows.Err(); err != nil {
		panic(fmt.Errorf("iterate images for shop %d: %w", id, err))
	}
	if err := rows.Close(); err != nil {
		panic(fmt.Errorf("close images for shop %d: %w", id, err))
	}

	if err := tx.Commit(); err != nil {
		panic(fmt.Errorf("commit get shop transaction: %w", err))
	}

	return shop, nil
}
