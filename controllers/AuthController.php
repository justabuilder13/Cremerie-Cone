<?php

namespace App\Controllers;

use App\Models\User;
use App\Providers\View;
use App\Providers\Validator;

class AuthController {

    // Formulaire de connexion
    public function create() {
        return View::render('auth/create');
    }

    // Connexion
    public function store(array $data) {
        $val = new Validator;
        $val->field('email', $data['email'] ?? '', 'courriel')->required()->email();
        $val->field('password', $data['password'] ?? '', 'mot de passe')->required();

        if ($val->isSuccess()) {
            $user = new User;
            if ($user->checkUser($data['email'], $data['password'])) {
                $_SESSION['flash'] = 'Bienvenue, ' . $_SESSION['user_name'] . '!';
                return View::redirect('');
            } else {
                $errors['message'] = 'Courriel ou mot de passe invalide.';
                return View::render('auth/create', ['errors' => $errors, 'user' => $data]);
            }
        } else {
            $errors = $val->getErrors();
            return View::render('auth/create', ['errors' => $errors, 'user' => $data]);
        }
    }

    // Déconnexion
    public function delete() {
        session_destroy();
        return View::redirect('login');
    }
}