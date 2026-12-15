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

        // Dans mes favoris?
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

        $saved = $this->savedImages($id);
        $errors = $this->validate($data, $saved);
        if ($errors) {
            $data['id'] = $id;
            // Remet les images gardées
            for ($i = 1; $i <= 3; $i++) {
                if (!empty($data["image{$i}_keep"]) && !empty($saved[$i])) {
                    $data["image{$i}_url"] = $saved[$i];
                }
            }
            return $this->renderForm('shop/edit', $data, $errors);
        }

        // Même propriétaire
        $data['owner_id'] = $_SESSION['user_id'];
        $shopModel = new Shop;
        $shopModel->update($data, $id);

        $this->saveDetails($id, $data, $saved);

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

        // Pas possible si elle a des commandes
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

    // Vérifie que la crèmerie est à moi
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

    // Validation
    private function validate($data, $saved = []) {
        $val = new Validator;
        $val->field('name', $data['name'] ?? '', 'nom')->required()->max(150);
        $val->field('address', $data['address'] ?? '', 'adresse')->required()->max(255);
        $val->field('province_id', $data['province_id'] ?? '', 'province')->int()->required();
        $val->field('city_id', $data['city_id'] ?? '', 'ville')->int()->required();
        $val->field('description', $data['description'] ?? '', 'description')->required()->max(2000);
        $val->field('image1_caption', $data['image1_caption'] ?? '', 'légende de l\'image 1')->required()->max(255);
        $val->field('image2_caption', $data['image2_caption'] ?? '', 'légende de l\'image 2')->max(255);
        $val->field('image3_caption', $data['image3_caption'] ?? '', 'légende de l\'image 3')->max(255);

        $errors = $val->getErrors() ?? [];

        // Ville dans la province
        if (!isset($errors['province_id']) && !isset($errors['city_id'])) {
            $cityModel = new City;
            $city = $cityModel->selectId($data['city_id']);
            if (!$city || $city['province_id'] != $data['province_id']) {
                $errors['city_id'] = 'Choisissez une ville de cette province.';
            }
        }

        // Images
        for ($i = 1; $i <= 3; $i++) {
            $file = $_FILES["image$i"] ?? null;
            $hasFile = $file && $file['error'] !== UPLOAD_ERR_NO_FILE;
            $hasImage = $hasFile || (!empty($data["image{$i}_keep"]) && !empty($saved[$i]));
            $caption = $data["image{$i}_caption"] ?? '';

            if ($hasFile && !$this->imageExtension($file)) {
                $errors["image$i"] = 'Choisissez une image JPG, PNG ou WebP de 2 Mo maximum.';
            } elseif ($i == 1 && !$hasImage) {
                $errors['image1'] = 'Choisissez une image.';
            }

            // Image et légende ensemble
            if ($i > 1 && $hasImage && !$caption) {
                $errors["image{$i}_caption"] = "Ajoutez une légende à l'image $i.";
            }
            if ($i > 1 && $caption && !$hasImage) {
                $errors["image$i"] = "Choisissez l'image $i.";
            }
        }

        // Catégories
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
    private function saveDetails($shopId, $data, $saved = []) {
        $shopCategory = new ShopCategory;
        $shopCategory->deleteByShop($shopId);
        foreach ($data['categories'] as $categoryId) {
            $shopCategory->insert(['shop_id' => $shopId, 'category_id' => $categoryId]);
        }

        $shopImage = new ShopImage;
        $shopImage->deleteByShop($shopId);
        $position = 1;
        for ($i = 1; $i <= 3; $i++) {
            $url = $this->imageUrl($i, $data, $saved);
            if ($url) {
                $shopImage->insert([
                    'shop_id' => $shopId,
                    'image_url' => $url,
                    'caption' => $data["image{$i}_caption"] ?? '',
                    'position' => $position
                ]);
                $position++;
            }
        }
    }

    // Images déjà enregistrées
    private function savedImages($shopId) {
        $imageModel = new ShopImage;
        $images = [];
        foreach ($imageModel->selectByShop($shopId) as $index => $image) {
            $images[$index + 1] = $image['image_url'];
        }
        return $images;
    }

    // Vraie image de 2 Mo max
    private function imageExtension($file) {
        if ($file['error'] !== UPLOAD_ERR_OK || $file['size'] == 0 || $file['size'] > 2 * 1024 * 1024) {
            return false;
        }

        $types = ['image/jpeg' => 'jpg', 'image/png' => 'png', 'image/webp' => 'webp'];
        $info = getimagesize($file['tmp_name']);
        return $types[$info['mime'] ?? ''] ?? false;
    }

    // Chemin de l'image
    private function imageUrl($i, $data, $saved) {
        $file = $_FILES["image$i"] ?? null;

        // Nouveau fichier
        if ($file && $file['error'] === UPLOAD_ERR_OK) {
            $name = uniqid('shop_') . '.' . $this->imageExtension($file);
            move_uploaded_file($file['tmp_name'], 'public/uploads/' . $name);
            return ASSET . '/uploads/' . $name;
        }

        // Image déjà enregistrée
        if (!empty($data["image{$i}_keep"]) && !empty($saved[$i])) {
            return $saved[$i];
        }

        return null;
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