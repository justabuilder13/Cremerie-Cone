<?php

namespace App\Controllers;

use App\Models\Shop;
use App\Models\ShopImage;
use App\Models\Category;
use App\Models\Review;
use App\Providers\View;

class ShopController {

    // Affiche la fiche d'une crèmerie
    public function show($id) {
        $shopModel = new Shop;
        $shop = $shopModel->selectDetail($id);

        if (!$shop) {
            http_response_code(404);
            return View::render('error', ['msg' => 'Cette crèmerie n\'existe pas.']);
        }

        $imageModel = new ShopImage;
        $categoryModel = new Category;
        $reviewModel = new Review;

        View::render('shop/show', [
            'shop' => $shop,
            'images' => $imageModel->selectByShop($id),
            'categories' => $categoryModel->selectByShop($id),
            'reviews' => $reviewModel->selectByShop($id)
        ]);
    }
}