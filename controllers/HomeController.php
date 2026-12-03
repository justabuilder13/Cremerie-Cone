<?php

namespace App\Controllers;

use App\Models\Shop;
use App\Models\Province;
use App\Models\City;
use App\Models\Category;
use App\Providers\View;

class HomeController {

    // Accueil avec recherche
    public function index() {
        $filters = Shop::cleanFilters($_GET);

        $shop = new Shop;
        $province = new Province;
        $city = new City;
        $category = new Category;

        View::render('home', [
            'shops' => $shop->search($filters),
            'provinces' => $province->selectWithShops(),
            'cities' => $city->selectWithShops(),
            'categories' => $category->select('name'),
            'filters' => $filters
        ]);
    }
}