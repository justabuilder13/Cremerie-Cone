<?php

namespace App\Controllers;

use App\Models\Shop;
use App\Models\Favorite;
use App\Providers\View;
use App\Providers\Auth;

class FavoriteController {

    public function __construct() {
        Auth::session();
    }

    // Mes favoris
    public function index() {
        $shopModel = new Shop;
        $shops = $shopModel->search(['favorite_of' => $_SESSION['user_id']]);

        View::render('shop/favorites', ['shops' => $shops]);
    }

    // Ajouter aux favoris
    public function store(array $data, $id) {
        $shopModel = new Shop;
        if (!$shopModel->selectId($id)) {
            http_response_code(404);
            return View::render('error', ['msg' => 'Cette crèmerie n\'existe pas.']);
        }

        // Une seule fois par crèmerie
        $favorite = new Favorite;
        if (!$favorite->exists($_SESSION['user_id'], $id)) {
            $favorite->insert(['user_id' => $_SESSION['user_id'], 'shop_id' => $id]);
        }

        $this->respond(true, 'Crèmerie ajoutée aux favoris.', $data, $id);
    }

    // Retirer des favoris
    public function delete(array $data, $id) {
        $favorite = new Favorite;
        $favorite->remove($_SESSION['user_id'], $id);

        $this->respond(false, 'Crèmerie retirée des favoris.', $data, $id);
    }

    // JSON pour le JS, sinon retour à la page
    private function respond($isFavorite, $message, $data, $id) {
        if (str_contains($_SERVER['HTTP_ACCEPT'] ?? '', 'application/json')) {
            header('Content-Type: application/json; charset=utf-8');
            echo json_encode(['favorite' => $isFavorite, 'message' => $message]);
            return;
        }

        $_SESSION['flash'] = $message;
        if (($data['from'] ?? '') == 'favorites') {
            return View::redirect('shops/favorites');
        }
        return View::redirect('shops/' . $id);
    }
}