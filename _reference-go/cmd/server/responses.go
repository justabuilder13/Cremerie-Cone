package main

import "cone/internal/models"

type shopsResponse struct {
	Shops []shopResponse `json:"shops"`
	Categories []categoryResponse `json:"categories"`
	Cities []cityResponse `json:"cities"`
}

type shopResponse struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
	Description string `json:"description"`
	Address addressResponse `json:"address"`
	AverageRating float64 `json:"average_rating"`
	Categories []string `json:"categories"`
	Image *imageResponse `json:"image"`
}

type addressResponse struct {
	Street string `json:"street"`
	City string `json:"city"`
	Province string `json:"province"`
}

type imageResponse struct {
	URL string `json:"url"`
	Caption string `json:"caption"`
}

type categoryResponse struct {
	ID int64  `json:"id"`
	Name string `json:"name"`
}

type cityResponse struct {
	ID int64  `json:"id"`
	Name string `json:"name"`
}

func newShopsResponse(shops []models.Shop, categories []models.Category, cities []models.City) shopsResponse {
	data := shopsResponse{
		Shops: make([]shopResponse, len(shops)),
		Categories: make([]categoryResponse, len(categories)),
		Cities: make([]cityResponse, len(cities)),
	}
	for i, shop := range shops {
		data.Shops[i] = shopResponse{
			ID: shop.ID,
			Name: shop.Name,
			Description: shop.Description,
			Address: addressResponse{
				Street: shop.Address.Street,
				City: shop.Address.City.Name,
				Province: shop.Address.City.Province.Name,
			},
			AverageRating: shop.AverageRating,
			Categories: make([]string, len(shop.Categories)),
		}
		for j, category := range shop.Categories {
			data.Shops[i].Categories[j] = category.Name
		}
		if len(shop.Images) > 0 {
			data.Shops[i].Image = &imageResponse{
				URL: shop.Images[0].URL,
				Caption: shop.Images[0].Caption,
			}
		}
	}
	for i, category := range categories {
		data.Categories[i] = categoryResponse{ID: category.ID, Name: category.Name}
	}
	for i, city := range cities {
		data.Cities[i] = cityResponse{ID: city.ID, Name: city.Name}
	}
	return data
}
