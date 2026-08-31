package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"

	"cone/internal/models"
	"cone/internal/validator"

	"github.com/go-playground/form/v4"
)

const (
	maxSearchChars          = 200
	maxShopNameChars        = 80
	maxShopDescriptionChars = 2000
	maxReviewTextChars      = 2000
	minPasswordChars        = 8
	maxPasswordChars        = 64
)

type HomeForm struct {
	Search              string  `form:"search"`
	CityID              int64   `form:"city_id"`
	Categories          []int64 `form:"categories"`
	Sort                string  `form:"sort"`
	validator.Validator `form:"-"`
}

func (f *HomeForm) Validate() {
	f.CheckField(validator.MaxChars(f.Search, maxSearchChars), "search", fmt.Sprintf(searchTooLongMsg, maxSearchChars))
	f.CheckField(validator.UniqueValues(f.Categories), "categories", invalidCategoriesMsg)
}

func (f HomeForm) HasCategory(id int64) bool {
	return slices.Contains(f.Categories, id)
}

type shopForm struct {
	Name                string  `form:"name"`
	Description         string  `form:"description"`
	StreetAddress       string  `form:"street_address"`
	ProvinceID          string  `form:"province_id"`
	CityID              int64   `form:"city_id"`
	Categories          []int64 `form:"categories"`
	Image1URL           string  `form:"image1_url"`
	Image1Caption       string  `form:"image1_caption"`
	Image2URL           string  `form:"image2_url"`
	Image2Caption       string  `form:"image2_caption"`
	Image3URL           string  `form:"image3_url"`
	Image3Caption       string  `form:"image3_caption"`
	validator.Validator `form:"-"`
}

func (f *shopForm) Validate() {
	f.CheckField(validator.NotBlank(f.Name), "name", nameRequiredMsg)
	f.CheckField(validator.MaxChars(f.Name, maxShopNameChars), "name", fmt.Sprintf(nameTooLongMsg, maxShopNameChars))
	f.CheckField(validator.MaxChars(f.Description, maxShopDescriptionChars), "description", fmt.Sprintf(descriptionTooLongMsg, maxShopDescriptionChars))
	f.CheckField(validator.NotBlank(f.StreetAddress), "street_address", streetAddressRequiredMsg)
	f.CheckField(validator.NotBlank(f.ProvinceID), "province_id", provinceRequiredMsg)
	f.CheckField(f.CityID != 0, "city_id", cityRequiredMsg)

	f.CheckField(validator.URL(f.Image1URL), "image1_url", invalidImageURLMsg)
	f.CheckField(validator.PresentTogether(f.Image1URL, f.Image1Caption), "image1_url", incompleteImageMsg)

	f.CheckField(validator.PresentTogether(f.Image2URL, f.Image2Caption), "image2_url", incompleteImageMsg)
	f.CheckField(f.Image2URL == "" || validator.URL(f.Image2URL), "image2_url", invalidImageURLMsg)

	f.CheckField(validator.PresentTogether(f.Image3URL, f.Image3Caption), "image3_url", incompleteImageMsg)
	f.CheckField(f.Image3URL == "" || validator.URL(f.Image3URL), "image3_url", invalidImageURLMsg)

	f.CheckField(len(f.Categories) > 0, "categories", categoriesRequiredMsg)
	f.CheckField(validator.UniqueValues(f.Categories), "categories", invalidCategoriesMsg)
}

func (f shopForm) HasCategory(id int64) bool {
	return slices.Contains(f.Categories, id)
}

func (f shopForm) Images() []models.Image {
	images := make([]models.Image, 0, 3)
	for _, image := range []models.Image{
		{URL: f.Image1URL, Caption: f.Image1Caption},
		{URL: f.Image2URL, Caption: f.Image2Caption},
		{URL: f.Image3URL, Caption: f.Image3Caption},
	} {
		if image.URL != "" {
			images = append(images, image)
		}
	}

	return images
}

type reviewCreateForm struct {
	Rating              int    `form:"rating"`
	Text                string `form:"text"`
	validator.Validator `form:"-"`
}

func (f *reviewCreateForm) Validate() {
	f.CheckField(validator.PermittedValue(f.Rating, 1, 2, 3, 4, 5), "rating", invalidRatingMsg)
	f.CheckField(validator.NotBlank(f.Text), "text", reviewRequiredMsg)
	f.CheckField(validator.MaxChars(f.Text, maxReviewTextChars), "text", fmt.Sprintf(reviewTooLongMsg, maxReviewTextChars))
}

type loginForm struct {
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}

func (f *loginForm) Validate() {
	f.CheckField(validator.NotBlank(f.Email), "email", emailRequiredMsg)
	f.CheckField(validator.NotBlank(f.Password), "password", passwordRequiredMsg)
	f.CheckField(validator.MaxChars(f.Password, maxPasswordChars), "password", fmt.Sprintf(passwordTooLongMsg, maxPasswordChars))
}

type userUpdateForm struct {
	Name                string `form:"name"`
	Email               string `form:"email"`
	validator.Validator `form:"-"`
}

func (f *userUpdateForm) Validate() {
	f.CheckField(validator.NotBlank(f.Name), "name", nameRequiredMsg)
	f.CheckField(validator.NotBlank(f.Email), "email", emailRequiredMsg)
	f.CheckField(validator.Matches(f.Email, validator.EmailRX), "email", invalidEmailMsg)
}

type userPasswordForm struct {
	OldPassword          string `form:"old_password"`
	NewPassword          string `form:"new_password"`
	PasswordConfirmation string `form:"password_confirmation"`
	validator.Validator  `form:"-"`
}

var (
	uppercaseRX = regexp.MustCompile(`[A-Z]`)
	digitRX     = regexp.MustCompile(`[0-9]`)
)

func (f *userPasswordForm) Validate() {
	f.CheckField(validator.NotBlank(f.OldPassword), "old_password", currentPasswordRequiredMsg)
	f.CheckField(validator.MaxChars(f.OldPassword, maxPasswordChars), "old_password", fmt.Sprintf(passwordTooLongMsg, maxPasswordChars))
	f.CheckField(validator.NotBlank(f.NewPassword), "new_password", passwordRequiredMsg)
	f.CheckField(validator.MinChars(f.NewPassword, minPasswordChars), "new_password", fmt.Sprintf(passwordTooShortMsg, minPasswordChars))
	f.CheckField(validator.MaxChars(f.NewPassword, maxPasswordChars), "new_password", fmt.Sprintf(passwordTooLongMsg, maxPasswordChars))
	f.CheckField(validator.Matches(f.NewPassword, uppercaseRX) && validator.Matches(f.NewPassword, digitRX), "new_password", passwordComplexityMsg)
	f.CheckField(validator.NotBlank(f.PasswordConfirmation), "password_confirmation", passwordRequiredMsg)
	f.CheckField(validator.MaxChars(f.PasswordConfirmation, maxPasswordChars), "password_confirmation", fmt.Sprintf(passwordTooLongMsg, maxPasswordChars))
	f.CheckField(f.PasswordConfirmation == f.NewPassword, "password_confirmation", passwordConfirmationMismatchMsg)
}

type registerForm struct {
	Name                string `form:"name"`
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}

func (f *registerForm) Validate() {
	f.CheckField(validator.NotBlank(f.Name), "name", nameRequiredMsg)
	f.CheckField(validator.NotBlank(f.Email), "email", emailRequiredMsg)
	f.CheckField(validator.Matches(f.Email, validator.EmailRX), "email", invalidEmailMsg)
	f.CheckField(validator.NotBlank(f.Password), "password", passwordRequiredMsg)
	f.CheckField(validator.MinChars(f.Password, minPasswordChars), "password", fmt.Sprintf(passwordTooShortMsg, minPasswordChars))
	f.CheckField(validator.MaxChars(f.Password, maxPasswordChars), "password", fmt.Sprintf(passwordTooLongMsg, maxPasswordChars))
	f.CheckField(validator.Matches(f.Password, uppercaseRX) && validator.Matches(f.Password, digitRX), "password", passwordComplexityMsg)
}

func (a *App) decodeGetForm(r *http.Request, dst any) error {
	return a.decodeForm(dst, r.URL.Query())
}

func (a *App) decodePostForm(r *http.Request, dst any) error {
	if err := r.ParseForm(); err != nil {
		return err
	}
	return a.decodeForm(dst, r.PostForm)
}

func (a *App) decodeForm(dst any, values url.Values) error {
	err := a.formDecoder.Decode(dst, values)
	if err != nil {
		var invalidDecoderError *form.InvalidDecoderError
		if errors.As(err, &invalidDecoderError) {
			panic(fmt.Errorf("decode form values: %w", err))
		}
		return err
	}
	return nil
}
