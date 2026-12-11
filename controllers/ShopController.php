<?php

namespace App\Controllers;

use App\Models\Shop;
use App\Models\ShopImage;
use App\Models\ShopCategory;
use App\Models\Category;
use App\Models\Province;
use App\Models\City;
use App\Models\Review;
use App\Models\Favorite;
use App\Providers\View;
use App\Providers\Validator;
use App\Providers\Auth;

class ShopController {

// Fiche d'une crèmerie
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

        // Est-ce que la crèmerie est dans mes favoris?
        $isFavorite = false;
        if (isset($_SESSION['user_id'])) {
            $favoriteModel = new Favorite;
            $isFavorite = $favoriteModel->exists($_SESSION['user_id'], $id);
        }

        View::render('shop/show', [
            'shop' => $shop,
            'images' => $imageModel->selectByShop($id),
            'categories' => $categoryModel->selectByShop($id),
            'reviews' => $reviewModel->selectByShop($id),
            'is_favorite' => $isFavorite
        ]);
    }

    // Mes crèmeries
    public function owned() {
        Auth::session();
        Auth::role('admin');

        $shopModel = new Shop;
        $shops = $shopModel->search(['owner_id' => $_SESSION['user_id']]);

        View::render('shop/owned', ['shops' => $shops]);
    }

    // Formulaire d'ajout
    public function create() {
        Auth::session();
        Auth::role('admin');

        $this->renderForm('shop/create');
    }

    // Ajouter
    public function store(array $data) {
        Auth::session();
        Auth::role('admin');

        $errors = $this->validate($data);
        if ($errors) {
            return $this->renderForm('shop/create', $data, $errors);
        }

        $data['owner_id'] = $_SESSION['user_id'];
        $shopModel = new Shop;
        $shopId = $shopModel->insert($data);

        if (!$shopId) {
            return View::render('error', ['msg' => 'Impossible d\'ajouter la crèmerie.']);
        }

        $this->saveDetails($shopId, $data);

        $_SESSION['flash'] = 'La crèmerie a été ajoutée.';
        return View::redirect('shops/' . $shopId);
    }

    // Formulaire de modification
    public function edit($id) {
        Auth::session();
        Auth::role('admin');

        $shop = $this->ownedShop($id);
        if (!$shop) {
            return;
        }

        $cityModel = new City;
        $city = $cityModel->selectId($shop['city_id']);
        $shop['province_id'] = $city['province_id'];

        $categoryModel = new Category;
        $shop['categories'] = array_column($categoryModel->selectByShop($id), 'id');

        $imageModel = new ShopImage;
        $images = $imageModel->selectByShop($id);
        foreach ($images as $index => $image) {
            $number = $index + 1;
            $shop["image{$number}_url"] = $image['image_url'];
            $shop["image{$number}_caption"] = $image['caption'];
        }

        $this->renderForm('shop/edit', $shop);
    }

    // Modifier
    public function update(array $data, $id) {
        Auth::session();
        Auth::role('admin');

        $shop = $this->ownedShop($id);
        if (!$shop) {
            return;
        }

        $errors = $this->validate($data);
        if ($errors) {
            $data['id'] = $id;
            return $this->renderForm('shop/edit', $data, $errors);
        }

        // Garde le même propriétaire
        $data['owner_id'] = $_SESSION['user_id'];
        $shopModel = new Shop;
        $shopModel->update($data, $id);

        $this->saveDetails($id, $data);

        $_SESSION['flash'] = 'La crèmerie a été modifiée.';
        return View::redirect('shops/' . $id);
    }

    // Supprimer
    public function delete(array $data, $id) {
        Auth::session();
        Auth::role('admin');

        $shop = $this->ownedShop($id);
        if (!$shop) {
            return;
        }

        // Impossible si la crèmerie a des commandes
        try {
            $shopModel = new Shop;
            $shopModel->delete($id);
        } catch (\PDOException $e) {
            $_SESSION['flash'] = 'Cette crèmerie a des commandes. Elle ne peut pas être supprimée.';
            return View::redirect('shops/' . $id . '/edit');
        }

        $_SESSION['flash'] = 'La crèmerie a été supprimée.';
        return View::redirect('shops/owned');
    }

    // Vérifie que la crèmerie existe et qu'elle est à moi
    private function ownedShop($id) {
        $shopModel = new Shop;
        $shop = $shopModel->selectId($id);

        if (!$shop) {
            http_response_code(404);
            View::render('error', ['msg' => 'Cette crèmerie n\'existe pas.']);
            return false;
        }

        if ($shop['owner_id'] != $_SESSION['user_id']) {
            http_response_code(403);
            View::render('error', ['msg' => 'Vous n\'avez pas accès à cette crèmerie.']);
            return false;
        }

        return $shop;
    }

    // Validation du formulaire
    private function validate($data) {
        $val = new Validator;
        $val->field('name', $data['name'] ?? '', 'nom')->required()->max(150);
        $val->field('address', $data['address'] ?? '', 'adresse')->required()->max(255);
        $val->field('province_id', $data['province_id'] ?? '', 'province')->int()->required();
        $val->field('city_id', $data['city_id'] ?? '', 'ville')->int()->required();
        $val->field('description', $data['description'] ?? '', 'description')->required()->max(2000);
        $val->field('image1_url', $data['image1_url'] ?? '', 'URL de l\'image 1')->required()->url()->max(2048);
        $val->field('image1_caption', $data['image1_caption'] ?? '', 'légende de l\'image 1')->required()->max(255);
        $val->field('image2_url', $data['image2_url'] ?? '', 'URL de l\'image 2')->url()->max(2048);
        $val->field('image2_caption', $data['image2_caption'] ?? '', 'légende de l\'image 2')->max(255);
        $val->field('image3_url', $data['image3_url'] ?? '', 'URL de l\'image 3')->url()->max(2048);
        $val->field('image3_caption', $data['image3_caption'] ?? '', 'légende de l\'image 3')->max(255);

        $errors = $val->getErrors() ?? [];

        // Ville dans la bonne province
        if (!isset($errors['province_id']) && !isset($errors['city_id'])) {
            $cityModel = new City;
            $city = $cityModel->selectId($data['city_id']);
            if (!$city || $city['province_id'] != $data['province_id']) {
                $errors['city_id'] = 'Choisissez une ville de cette province.';
            }
        }

        // Images 2 et 3 : l'URL et la légende vont ensemble
        for ($i = 2; $i <= 3; $i++) {
            $url = $data["image{$i}_url"] ?? '';
            $caption = $data["image{$i}_caption"] ?? '';
            if ($url && !$caption) {
                $errors["image{$i}_caption"] = "Ajoutez une légende à l'image $i.";
            }
            if ($caption && !$url) {
                $errors["image{$i}_url"] = "Ajoutez l'URL de l'image $i.";
            }
        }

        // Au moins une catégorie, et seulement des catégories qui existent
        $categoryModel = new Category;
        $categoryIds = array_column($categoryModel->select(), 'id');
        if (empty($data['categories']) || !is_array($data['categories'])) {
            $errors['categories'] = 'Choisissez au moins une catégorie.';
        } elseif (array_diff($data['categories'], $categoryIds)) {
            $errors['categories'] = 'Cette catégorie n\'existe pas.';
        }

        return $errors;
    }

    // Catégories et images
    private function saveDetails($shopId, $data) {
        $shopCategory = new ShopCategory;
        $shopCategory->deleteByShop($shopId);
        foreach ($data['categories'] as $categoryId) {
            $shopCategory->insert(['shop_id' => $shopId, 'category_id' => $categoryId]);
        }

        $shopImage = new ShopImage;
        $shopImage->deleteByShop($shopId);
        $position = 1;
        for ($i = 1; $i <= 3; $i++) {
            if (!empty($data["image{$i}_url"])) {
                $shopImage->insert([
                    'shop_id' => $shopId,
                    'image_url' => $data["image{$i}_url"],
                    'caption' => $data["image{$i}_caption"] ?? '',
                    'position' => $position
                ]);
                $position++;
            }
        }
    }

    // Affiche le formulaire
    private function renderForm($template, $shop = [], $errors = []) {
        $provinceModel = new Province;
        $cityModel = new City;
        $categoryModel = new Category;

        View::render($template, [
            'shop' => $shop,
            'errors' => $errors,
            'provinces' => $provinceModel->select('name'),
            'cities' => $cityModel->select('name'),
            'categories' => $categoryModel->select('name')
        ]);
    }
}