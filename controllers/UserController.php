<?php

namespace App\Controllers;

use App\Models\User;
use App\Models\CustomerProfile;
use App\Providers\View;
use App\Providers\Validator;

class UserController {

    // Formulaire d'inscription
    public function create() {
        return View::render('user/create');
    }

    // Inscription
    public function store(array $data) {
        $val = new Validator;
        $val->field('first_name', $data['first_name'] ?? '', 'prénom')->required()->max(100);
        $val->field('last_name', $data['last_name'] ?? '', 'nom')->required()->max(100);
        $val->field('email', $data['email'] ?? '', 'courriel')->required()->email()->max(254)->unique('User');
        $val->field('password', $data['password'] ?? '', 'mot de passe')->required()->password();
        $val->field('password_confirmation', $data['password_confirmation'] ?? '', 'confirmation')->required()->match($data['password'] ?? '');        

        if ($val->isSuccess()) {
            $user = new User;
            $data['password_hash'] = $user->hashPassword($data['password']);
            $data['role'] = 'customer';
            $userId = $user->insert($data);

            if ($userId) {
                $profile = new CustomerProfile;
                $profile->insert(['user_id' => $userId]);

                $_SESSION['flash'] = 'Votre compte a été créé. Vous pouvez maintenant vous connecter.';
                return View::redirect('login');
            } else {
                return View::render('error', ['msg' => 'Impossible de créer le compte.']);
            }
        } else {
            $errors = $val->getErrors();
            return View::render('user/create', ['errors' => $errors, 'user' => $data]);
        }
    }
}