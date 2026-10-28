package main

import (
	"cone/internal/assert"
	"cone/internal/models"
	"cone/internal/validator"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
)

func (a *App) handleCitiesAPI(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}

	var input struct {
		ProvinceID string `json:"province_id"`
	}

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	input.ProvinceID = strings.TrimSpace(input.ProvinceID)
	if input.ProvinceID == "" {
		http.Error(w, "Province ID is required", http.StatusBadRequest)
		return
	}

	cityIDs, err := a.shops.GetCityIDsByProvince(input.ProvinceID)
	if err != nil {
		if errors.Is(err, models.ErrProvinceNotFound) {
			http.Error(w, "Province not found", http.StatusNotFound)
			return
		}

		a.logger.Error("failed to retrieve cities", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(struct {
		CityIDs []int64 `json:"city_ids"`
	}{CityIDs: cityIDs}); err != nil {
		a.logger.Error("failed to encode cities response", "error", err)
	}
}
func (a *App) handlePasswordValidateAPI(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}

	var input *struct {
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&input); err != nil || input == nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	var v validator.Validator
	validatePassword(&v, "password", input.Password)

	status := http.StatusOK
	if !v.Valid() {
		status = http.StatusUnprocessableEntity
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(struct {
		Valid       bool              `json:"valid"`
		FieldErrors map[string]string `json:"field_errors,omitempty"`
	}{
		Valid:       v.Valid(),
		FieldErrors: v.FieldErrors,
	}); err != nil {
		a.logger.Error("failed to encode password validation response", "error", err)
	}
}
func (a *App) handleHome(w http.ResponseWriter, r *http.Request) {
	var form HomeForm
	if err := a.decodeGetForm(r, &form); err != nil {
		a.clientError(w, http.StatusBadRequest)
		return
	}
	if form.Sort == "" {
		form.Sort = string(models.SortByName)
	}

	form.Validate()
	if !form.Valid() {
		a.clientError(w, http.StatusBadRequest)
		return
	}

	shops, err := a.shops.All(models.Filters{
		Search:      form.Search,
		CityID:      form.CityID,
		CategoryIDs: form.Categories,
	}, models.SortOrder(form.Sort))
	if err != nil {
		if errors.Is(err, models.ErrCityNotFound) || errors.Is(err, models.ErrCategoryNotFound) {
			a.clientError(w, http.StatusBadRequest)
			return
		}
		assert.Unreachable(err)
	}

	data := a.newTemplateData(r)
	data.Shops = shops
	data.Categories = a.shops.GetAllCategories()
	data.Cities = a.shops.GetAllCities()
	data.Form = form

	a.render(w, http.StatusOK, "home.gotmpl", data)
}

func (a *App) handleShopsAPI(w http.ResponseWriter, r *http.Request) {
	var form HomeForm
	if err := a.decodeGetForm(r, &form); err != nil {
		http.Error(w, "Invalid filters", http.StatusBadRequest)
		return
	}
	if form.Sort == "" {
		form.Sort = string(models.SortByName)
	}

	form.Validate()
	if !form.Valid() {
		http.Error(w, "Invalid filters", http.StatusBadRequest)
		return
	}

	shops, err := a.shops.All(models.Filters{
		Search:      form.Search,
		CityID:      form.CityID,
		CategoryIDs: form.Categories,
	}, models.SortOrder(form.Sort))
	if err != nil {
		if errors.Is(err, models.ErrCityNotFound) || errors.Is(err, models.ErrCategoryNotFound) {
			http.Error(w, "Invalid filters", http.StatusBadRequest)
			return
		}
		assert.Unreachable(err)
	}

	data := newShopsResponse(shops, a.shops.GetAllCategories(), a.shops.GetAllCities())

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		a.logger.Error("failed to encode shops response", "error", err)
	}
}

func (a *App) handleOwnedShops(w http.ResponseWriter, r *http.Request) {
	data := a.newTemplateData(r)
	data.Shops = a.shops.Owned(a.authenticatedUserID(r))

	a.render(w, http.StatusOK, "owned_shops.gotmpl", data)
}

func (a *App) handleFavoriteShops(w http.ResponseWriter, r *http.Request) {
	data := a.newTemplateData(r)
	data.Shops = a.shops.Favorites(a.authenticatedUserID(r))

	a.render(w, http.StatusOK, "favorite_shops.gotmpl", data)
}

func (a *App) handleShopCreate(w http.ResponseWriter, r *http.Request) {
	data := a.newTemplateData(r)
	data.Categories = a.shops.GetAllCategories()
	data.Provinces = a.shops.GetAllProvinces()
	data.Cities = a.shops.GetAllCities()
	data.Form = shopForm{}
	a.render(w, http.StatusOK, "shop_create.gotmpl", data)
}

func (a *App) handleShopCreatePost(w http.ResponseWriter, r *http.Request) {
	var form shopForm

	if err := a.decodePostForm(r, &form); err != nil {
		a.clientError(w, http.StatusBadRequest)
		return
	}

	form.Validate()
	if !form.Valid() {
		data := a.newTemplateData(r)
		data.Categories = a.shops.GetAllCategories()
		data.Provinces = a.shops.GetAllProvinces()
		data.Cities = a.shops.GetAllCities()
		data.Form = form
		a.render(w, http.StatusUnprocessableEntity, "shop_create.gotmpl", data)
		return
	}

	categories := make([]models.Category, len(form.Categories))
	for i, categoryID := range form.Categories {
		categories[i].ID = categoryID
	}

	shopID, err := a.shops.Insert(models.Shop{
		OwnerID:     a.authenticatedUserID(r),
		Name:        form.Name,
		Description: form.Description,
		Address: models.Address{
			Street: form.StreetAddress,
			City: models.City{
				ID:       form.CityID,
				Province: models.Province{ID: form.ProvinceID},
			},
		},
		Categories: categories,
		Images:     form.Images(),
	})
	if err != nil {
		switch {
		case errors.Is(err, models.ErrUserNotFound):
			a.clientError(w, http.StatusUnauthorized)
			return
		case errors.Is(err, models.ErrProvinceNotFound):
			form.AddFieldError("province_id", invalidProvinceMsg)
		case errors.Is(err, models.ErrCityNotFound):
			form.AddFieldError("city_id", invalidCityMsg)
		case errors.Is(err, models.ErrCityProvinceMismatch):
			form.AddFieldError("city_id", cityProvinceMismatchMsg)
		case errors.Is(err, models.ErrCategoryNotFound):
			form.AddFieldError("categories", invalidCategoriesMsg)
		default:
			assert.Unreachable(err)
		}

		data := a.newTemplateData(r)
		data.Categories = a.shops.GetAllCategories()
		data.Provinces = a.shops.GetAllProvinces()
		data.Cities = a.shops.GetAllCities()
		data.Form = form
		a.render(w, http.StatusUnprocessableEntity, "shop_create.gotmpl", data)
		return
	}

	a.flash(r.Context(), "Crèmerie ajoutée avec succès!")
	http.Redirect(w, r, fmt.Sprintf("/shops/%d", shopID), http.StatusSeeOther)
}

func (a *App) handleShopDetail(w http.ResponseWriter, r *http.Request) {
	shopID, err := readIDParam(r)
	if err != nil {
		a.clientError(w, http.StatusNotFound)
		return
	}

	shop, err := a.shops.Get(shopID)
	if err != nil {
		if errors.Is(err, models.ErrShopNotFound) {
			a.clientError(w, http.StatusNotFound)
			return
		}

		assert.Unreachable(err)
	}

	data := a.newTemplateData(r)
	data.Shop = shop
	data.Reviews = a.shops.GetReviews(shop.ID)

	userID := a.authenticatedUserID(r)
	data.CanEdit = userID != 0 && shop.OwnerID == userID
	data.CanReview = userID != 0 && shop.OwnerID != userID
	if userID != 0 {
		data.IsFavorite = a.users.HasFavoritedShop(userID, shop.ID)
	}
	if data.CanReview {
		hasReviewed := a.users.HasReviewedShop(userID, shop.ID)
		data.CanReview = !hasReviewed
	}

	a.render(w, http.StatusOK, "shop_detail.gotmpl", data)
}

func (a *App) handleFavoriteCreatePost(w http.ResponseWriter, r *http.Request) {
	shopID, err := readIDParam(r)
	if err != nil {
		a.clientError(w, http.StatusNotFound)
		return
	}

	if err := a.users.AddFavorite(a.authenticatedUserID(r), shopID); err != nil {
		switch {
		case errors.Is(err, models.ErrUserNotFound):
			a.clientError(w, http.StatusUnauthorized)
		case errors.Is(err, models.ErrShopNotFound):
			a.clientError(w, http.StatusNotFound)
		default:
			assert.Unreachable(err)
		}
		return
	}
	a.flash(r.Context(), "Crèmerie ajoutée aux favoris!")
	http.Redirect(w, r, fmt.Sprintf("/shops/%d", shopID), http.StatusSeeOther)
}

func (a *App) handleFavoriteDeletePost(w http.ResponseWriter, r *http.Request) {
	shopID, err := readIDParam(r)
	if err != nil {
		a.clientError(w, http.StatusNotFound)
		return
	}

	if err := a.users.RemoveFavorite(a.authenticatedUserID(r), shopID); err != nil {
		switch {
		case errors.Is(err, models.ErrUserNotFound):
			a.clientError(w, http.StatusUnauthorized)
		case errors.Is(err, models.ErrShopNotFound):
			a.clientError(w, http.StatusNotFound)
		default:
			assert.Unreachable(err)
		}
		return
	}
	a.flash(r.Context(), "Crèmerie retirée des favoris!")
	http.Redirect(w, r, fmt.Sprintf("/shops/%d", shopID), http.StatusSeeOther)
}

func (a *App) handleShopEdit(w http.ResponseWriter, r *http.Request) {
	shopID, err := readIDParam(r)
	if err != nil {
		a.clientError(w, http.StatusNotFound)
		return
	}

	shop, err := a.shops.Get(shopID)
	if err != nil {
		if errors.Is(err, models.ErrShopNotFound) {
			a.clientError(w, http.StatusNotFound)
			return
		}

		assert.Unreachable(err)
	}

	if shop.OwnerID != a.authenticatedUserID(r) {
		a.clientError(w, http.StatusForbidden)
		return
	}

	form := shopForm{
		Name:          shop.Name,
		Description:   shop.Description,
		StreetAddress: shop.Address.Street,
		ProvinceID:    shop.Address.City.Province.ID,
		CityID:        shop.Address.City.ID,
		Categories:    make([]int64, 0, len(shop.Categories)),
	}
	for _, category := range shop.Categories {
		form.Categories = append(form.Categories, category.ID)
	}
	if len(shop.Images) > 0 {
		form.Image1URL = shop.Images[0].URL
		form.Image1Caption = shop.Images[0].Caption
	}
	if len(shop.Images) > 1 {
		form.Image2URL = shop.Images[1].URL
		form.Image2Caption = shop.Images[1].Caption
	}
	if len(shop.Images) > 2 {
		form.Image3URL = shop.Images[2].URL
		form.Image3Caption = shop.Images[2].Caption
	}

	data := a.newTemplateData(r)
	data.Shop = shop
	data.Categories = a.shops.GetAllCategories()
	data.Provinces = a.shops.GetAllProvinces()
	data.Cities = a.shops.GetAllCities()
	data.Form = form

	a.render(w, http.StatusOK, "shop_edit.gotmpl", data)
}

func (a *App) handleShopEditPost(w http.ResponseWriter, r *http.Request) {
	shopID, err := readIDParam(r)
	if err != nil {
		a.clientError(w, http.StatusNotFound)
		return
	}

	shop, err := a.shops.Get(shopID)
	if err != nil {
		if errors.Is(err, models.ErrShopNotFound) {
			a.clientError(w, http.StatusNotFound)
			return
		}

		assert.Unreachable(err)
	}

	if shop.OwnerID != a.authenticatedUserID(r) {
		a.clientError(w, http.StatusForbidden)
		return
	}

	var form shopForm
	if err := a.decodePostForm(r, &form); err != nil {
		a.clientError(w, http.StatusBadRequest)
		return
	}

	form.Validate()
	if !form.Valid() {
		data := a.newTemplateData(r)
		data.Shop = shop
		data.Categories = a.shops.GetAllCategories()
		data.Provinces = a.shops.GetAllProvinces()
		data.Cities = a.shops.GetAllCities()
		data.Form = form
		a.render(w, http.StatusUnprocessableEntity, "shop_edit.gotmpl", data)
		return
	}

	shop.Name = form.Name
	shop.Description = form.Description
	shop.Address.Street = form.StreetAddress
	shop.Address.City.ID = form.CityID
	shop.Address.City.Province.ID = form.ProvinceID
	shop.Categories = make([]models.Category, len(form.Categories))
	for i, categoryID := range form.Categories {
		shop.Categories[i].ID = categoryID
	}
	shop.Images = form.Images()

	if err := a.shops.Update(shop); err != nil {
		switch {
		case errors.Is(err, models.ErrShopNotFound):
			a.clientError(w, http.StatusNotFound)
			return
		case errors.Is(err, models.ErrProvinceNotFound):
			form.AddFieldError("province_id", invalidProvinceMsg)
		case errors.Is(err, models.ErrCityNotFound):
			form.AddFieldError("city_id", invalidCityMsg)
		case errors.Is(err, models.ErrCityProvinceMismatch):
			form.AddFieldError("city_id", cityProvinceMismatchMsg)
		case errors.Is(err, models.ErrCategoryNotFound):
			form.AddFieldError("categories", invalidCategoriesMsg)
		default:
			assert.Unreachable(err)
		}

		data := a.newTemplateData(r)
		data.Shop = shop
		data.Categories = a.shops.GetAllCategories()
		data.Provinces = a.shops.GetAllProvinces()
		data.Cities = a.shops.GetAllCities()
		data.Form = form
		a.render(w, http.StatusUnprocessableEntity, "shop_edit.gotmpl", data)
		return
	}

	a.flash(r.Context(), "Crèmerie modifiée avec succès!")
	http.Redirect(w, r, fmt.Sprintf("/shops/%d", shop.ID), http.StatusSeeOther)
}

func (a *App) handleShopDeletePost(w http.ResponseWriter, r *http.Request) {
	shopID, err := readIDParam(r)
	if err != nil {
		a.clientError(w, http.StatusNotFound)
		return
	}

	if err := a.shops.Delete(shopID, a.authenticatedUserID(r)); err != nil {
		switch {
		case errors.Is(err, models.ErrShopNotFound):
			a.clientError(w, http.StatusNotFound)
		case errors.Is(err, models.ErrShopNotOwned):
			a.clientError(w, http.StatusForbidden)
		default:
			assert.Unreachable(err)
		}
		return
	}

	a.flash(r.Context(), "Crèmerie supprimée avec succès!")
	http.Redirect(w, r, "/shops/owned", http.StatusSeeOther)
}

func (a *App) handleReviewCreate(w http.ResponseWriter, r *http.Request) {
	shopID, err := readIDParam(r)
	if err != nil {
		a.clientError(w, http.StatusNotFound)
		return
	}

	shop, err := a.shops.Get(shopID)
	if err != nil {
		if errors.Is(err, models.ErrShopNotFound) {
			a.clientError(w, http.StatusNotFound)
			return
		}

		assert.Unreachable(err)
	}

	if shop.OwnerID == a.authenticatedUserID(r) {
		a.clientError(w, http.StatusForbidden)
		return
	}

	data := a.newTemplateData(r)
	data.Shop = shop
	data.Form = reviewCreateForm{}

	a.render(w, http.StatusOK, "review_create.gotmpl", data)
}

func (a *App) handleReviewCreatePost(w http.ResponseWriter, r *http.Request) {
	shopID, err := readIDParam(r)
	if err != nil {
		a.clientError(w, http.StatusNotFound)
		return
	}

	shop, err := a.shops.Get(shopID)
	if err != nil {
		if errors.Is(err, models.ErrShopNotFound) {
			a.clientError(w, http.StatusNotFound)
			return
		}

		assert.Unreachable(err)
	}

	if shop.OwnerID == a.authenticatedUserID(r) {
		a.clientError(w, http.StatusForbidden)
		return
	}

	var form reviewCreateForm
	if err := a.decodePostForm(r, &form); err != nil {
		a.clientError(w, http.StatusBadRequest)
		return
	}

	form.Validate()
	if !form.Valid() {
		data := a.newTemplateData(r)
		data.Shop = shop
		data.Form = form
		a.render(w, http.StatusUnprocessableEntity, "review_create.gotmpl", data)
		return
	}

	err = a.shops.InsertReview(shop.ID, a.authenticatedUserID(r), form.Rating, form.Text)
	if err != nil {
		if errors.Is(err, models.ErrShopNotFound) {
			a.clientError(w, http.StatusNotFound)
			return
		}
		if errors.Is(err, models.ErrUserNotFound) {
			a.clientError(w, http.StatusUnauthorized)
			return
		}
		if errors.Is(err, models.ErrShopOwnerReview) {
			a.clientError(w, http.StatusForbidden)
			return
		}
		if errors.Is(err, models.ErrDuplicateReview) {
			form.AddNonFieldError(duplicateReviewMsg)
			data := a.newTemplateData(r)
			data.Shop = shop
			data.Form = form
			a.render(w, http.StatusUnprocessableEntity, "review_create.gotmpl", data)
			return
		}

		assert.Unreachable(err)
	}

	a.flash(r.Context(), "Avis publié avec succès!")
	http.Redirect(w, r, fmt.Sprintf("/shops/%d", shop.ID), http.StatusSeeOther)
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	data := a.newTemplateData(r)
	data.Form = loginForm{}

	a.render(w, http.StatusOK, "login.gotmpl", data)
}

func (a *App) handleLoginPost(w http.ResponseWriter, r *http.Request) {
	var form loginForm

	if err := a.decodePostForm(r, &form); err != nil {
		a.clientError(w, http.StatusBadRequest)
		return
	}

	form.Validate()
	if !form.Valid() {
		data := a.newTemplateData(r)
		data.Form = form
		a.render(w, http.StatusUnprocessableEntity, "login.gotmpl", data)
		return
	}

	userID, err := a.users.Authenticate(form.Email, form.Password)
	if err != nil {
		if errors.Is(err, models.ErrInvalidCredentials) {
			form.AddNonFieldError(invalidCredentialsMsg)
			data := a.newTemplateData(r)
			data.Form = form
			a.render(w, http.StatusUnprocessableEntity, "login.gotmpl", data)
			return
		}

		assert.Unreachable(err)
	}

	a.login(r.Context(), userID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) handleRegister(w http.ResponseWriter, r *http.Request) {
	data := a.newTemplateData(r)
	data.Form = registerForm{}

	a.render(w, http.StatusOK, "register.gotmpl", data)
}

func (a *App) handleRegisterPost(w http.ResponseWriter, r *http.Request) {
	var form registerForm

	if err := a.decodePostForm(r, &form); err != nil {
		a.clientError(w, http.StatusBadRequest)
		return
	}

	form.Validate()
	if !form.Valid() {
		data := a.newTemplateData(r)
		data.Form = form
		a.render(w, http.StatusUnprocessableEntity, "register.gotmpl", data)
		return
	}

	err := a.users.Insert(form.Name, form.Email, form.Password)
	if err != nil {
		if errors.Is(err, models.ErrDuplicateEmail) {
			form.AddFieldError("email", duplicateEmailMsg)
			data := a.newTemplateData(r)
			data.Form = form
			a.render(w, http.StatusUnprocessableEntity, "register.gotmpl", data)
			return
		}

		assert.Unreachable(err)
	}

	a.flash(r.Context(), "Compte créé avec succès!")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (a *App) handleUserDetail(w http.ResponseWriter, r *http.Request) {
	user, err := a.users.Get(a.authenticatedUserID(r))
	if err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			a.clientError(w, http.StatusUnauthorized)
			return
		}

		assert.Unreachable(err)
	}

	data := a.newTemplateData(r)
	data.User = user
	a.render(w, http.StatusOK, "user_detail.gotmpl", data)
}

func (a *App) handleUserEdit(w http.ResponseWriter, r *http.Request) {
	user, err := a.users.Get(a.authenticatedUserID(r))
	if err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			a.clientError(w, http.StatusUnauthorized)
			return
		}

		assert.Unreachable(err)
	}

	data := a.newTemplateData(r)
	data.Form = userUpdateForm{
		Name:  user.Name,
		Email: user.Email,
	}
	a.render(w, http.StatusOK, "user_edit.gotmpl", data)
}

func (a *App) handleUserEditPost(w http.ResponseWriter, r *http.Request) {
	var form userUpdateForm

	if err := a.decodePostForm(r, &form); err != nil {
		a.clientError(w, http.StatusBadRequest)
		return
	}

	form.Validate()
	if !form.Valid() {
		data := a.newTemplateData(r)
		data.Form = form
		a.render(w, http.StatusUnprocessableEntity, "user_edit.gotmpl", data)
		return
	}

	err := a.users.Update(a.authenticatedUserID(r), form.Name, form.Email)
	if err != nil {
		if errors.Is(err, models.ErrDuplicateEmail) {
			form.AddFieldError("email", duplicateEmailMsg)
			data := a.newTemplateData(r)
			data.Form = form
			a.render(w, http.StatusUnprocessableEntity, "user_edit.gotmpl", data)
			return
		}
		if errors.Is(err, models.ErrUserNotFound) {
			a.clientError(w, http.StatusUnauthorized)
			return
		}

		assert.Unreachable(err)
	}

	a.flash(r.Context(), "Compte modifié avec succès!")
	http.Redirect(w, r, "/user", http.StatusSeeOther)
}

func (a *App) handleUserPassword(w http.ResponseWriter, r *http.Request) {
	data := a.newTemplateData(r)
	data.Form = userPasswordForm{}
	a.render(w, http.StatusOK, "user_password.gotmpl", data)
}

func (a *App) handleUserPasswordPost(w http.ResponseWriter, r *http.Request) {
	var form userPasswordForm

	if err := a.decodePostForm(r, &form); err != nil {
		a.clientError(w, http.StatusBadRequest)
		return
	}

	form.Validate()
	if !form.Valid() {
		data := a.newTemplateData(r)
		data.Form = form
		a.render(w, http.StatusUnprocessableEntity, "user_password.gotmpl", data)
		return
	}

	err := a.users.UpdatePassword(a.authenticatedUserID(r), form.OldPassword, form.NewPassword)
	if err != nil {
		if errors.Is(err, models.ErrInvalidCredentials) {
			form.AddFieldError("old_password", currentPasswordIncorrectMsg)
			data := a.newTemplateData(r)
			data.Form = form
			a.render(w, http.StatusUnprocessableEntity, "user_password.gotmpl", data)
			return
		}
		if errors.Is(err, models.ErrUserNotFound) {
			a.clientError(w, http.StatusUnauthorized)
			return
		}

		assert.Unreachable(err)
	}

	a.flash(r.Context(), "Mot de passe modifié avec succès!")
	http.Redirect(w, r, "/user", http.StatusSeeOther)
}

func (a *App) handleUserDelete(w http.ResponseWriter, r *http.Request) {
	data := a.newTemplateData(r)
	a.render(w, http.StatusOK, "user_delete.gotmpl", data)
}

func (a *App) handleUserDeletePost(w http.ResponseWriter, r *http.Request) {
	if err := a.users.Delete(a.authenticatedUserID(r)); err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			a.clientError(w, http.StatusUnauthorized)
			return
		}
		assert.Unreachable(err)
	}

	a.logout(r.Context())
	a.flash(r.Context(), "Compte supprimé avec succès!")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (a *App) handleLogoutPost(w http.ResponseWriter, r *http.Request) {
	a.logout(r.Context())
	a.flash(r.Context(), "Vous êtes maintenant déconnecté.")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
