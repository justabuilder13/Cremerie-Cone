<?php

namespace App\Controllers;

use App\Models\Shop;
use App\Models\Review;
use App\Models\User;
use App\Providers\View;
use App\Providers\Validator;
use App\Providers\Auth;

class ReviewController {

    public function __construct() {
        Auth::session();
    }

    // Publier un avis
    public function store(array $data, $id) {
        $shopModel = new Shop;
        if (!$shopModel->selectId($id)) {
            http_response_code(404);
            return View::render('error', ['msg' => 'Cette crèmerie n\'existe pas.']);
        }

        $val = new Validator;
        $val->field('rating', $data['rating'] ?? '', 'note')->int()->required();
        $val->field('comment', $data['comment'] ?? '', 'commentaire')->required()->max(2000);
        $errors = $val->getErrors() ?? [];

        if (!isset($errors['rating']) && ($data['rating'] < 1 || $data['rating'] > 5)) {
            $errors['rating'] = 'La note doit être entre 1 et 5.';
        }

        // Un seul avis par crèmerie
        $reviewModel = new Review;
        if ($reviewModel->exists($_SESSION['user_id'], $id)) {
            $errors['comment'] = 'Vous avez déjà donné votre avis sur cette crèmerie.';
        }

        if ($errors) {
            return $this->respondErrors($errors, $id);
        }

        $reviewModel->insert([
            'user_id' => $_SESSION['user_id'],
            'shop_id' => $id,
            'rating' => $data['rating'],
            'comment' => trim($data['comment'])
        ]);

        // Réponse pour le JS
        if ($this->wantsJson()) {
            $userModel = new User;
            $user = $userModel->selectId($_SESSION['user_id']);

            header('Content-Type: application/json; charset=utf-8');
            echo json_encode([
                'message' => 'Merci pour votre avis!',
                'count' => count($reviewModel->selectByShop($id)),
                'review' => [
                    'name' => $user['first_name'] . ' ' . mb_substr($user['last_name'], 0, 1) . '.',
                    'rating' => (int) $data['rating'],
                    'comment' => trim($data['comment']),
                    'date' => date('d/m/Y')
                ]
            ]);
            return;
        }

        $_SESSION['flash'] = 'Merci pour votre avis!';
        return View::redirect('shops/' . $id . '#avis');
    }

    // Erreur
    private function respondErrors($errors, $id) {
        if ($this->wantsJson()) {
            http_response_code(422);
            header('Content-Type: application/json; charset=utf-8');
            echo json_encode(['errors' => $errors]);
            return;
        }

        $_SESSION['flash'] = implode(' ', $errors);
        return View::redirect('shops/' . $id . '#avis');
    }

    // Vrai si la demande vient du JS
    private function wantsJson() {
        return str_contains($_SERVER['HTTP_ACCEPT'] ?? '', 'application/json');
    }
}