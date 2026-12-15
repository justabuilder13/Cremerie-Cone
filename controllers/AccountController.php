<?php

namespace App\Controllers;

use App\Models\User;
use App\Models\CustomerProfile;
use App\Models\Province;
use App\Models\City;
use App\Providers\View;
use App\Providers\Validator;
use App\Providers\Auth;

class AccountController {

    // Mon profil
    public function show() {
        Auth::session();

        $userModel = new User;
        $user = $userModel->selectProfile($_SESSION['user_id']);

        View::render('account/show', ['user' => $user]);
    }

    // Formulaire de modification
    public function edit() {
        Auth::session();

        $userModel = new User;
        $user = $userModel->selectProfile($_SESSION['user_id']);

        $this->renderForm($user);
    }

    // Modifier mon profil
    public function update(array $data) {
        Auth::session();

        // Toujours MON compte
        $userId = $_SESSION['user_id'];

        // Champs manquants
        foreach (['first_name', 'last_name', 'email', 'phone', 'address', 'birth_date', 'province_id', 'city_id', 'postal_code'] as $key) {
            $value = $data[$key] ?? '';
            $data[$key] = is_string($value) ? trim($value) : '';
        }

        $errors = $this->validate($data, $userId);
        if ($errors) {
            return $this->renderForm($data, $errors);
        }

        // Seulement ces champs
        $userModel = new User;
        $userModel->update([
            'first_name' => $data['first_name'],
            'last_name' => $data['last_name'],
            'email' => $data['email']
        ], $userId);

        // Champ vide
        $profile = [
            'phone' => $data['phone'] ?: null,
            'address' => $data['address'] ?: null,
            'birth_date' => $data['birth_date'] ?: null,
            'city_id' => $data['city_id'] ?: null,
            'postal_code' => $data['postal_code'] ? strtoupper($data['postal_code']) : null
        ];

        // On met à jour le profil
        $profileModel = new CustomerProfile;
        $saved = $profileModel->unique('user_id', $userId);
        if ($saved) {
            $profileModel->update($profile, $saved['id']);
        } else {
            $profile['user_id'] = $userId;
            $profileModel->insert($profile);
        }

        // Le prénom affiché dans le menu
        $_SESSION['user_name'] = $data['first_name'];

        $_SESSION['flash'] = 'Votre profil a été modifié.';
        return View::redirect('account');
    }

    // Validation du formulaire
    private function validate($data, $userId) {
        $val = new Validator;
        $val->field('first_name', $data['first_name'], 'prénom')->required()->max(100);
        $val->field('last_name', $data['last_name'], 'nom')->required()->max(100);
        $val->field('email', $data['email'], 'courriel')->required()->email()->max(254);
        $val->field('phone', $data['phone'], 'téléphone')->max(30);
        $val->field('address', $data['address'], 'adresse')->max(255);

        $errors = $val->getErrors() ?? [];

        // Courriel déjà pris par quelqu'un d'autre
        if (!isset($errors['email'])) {
            $userModel = new User;
            $other = $userModel->unique('email', $data['email']);
            if ($other && $other['id'] != $userId) {
                $errors['email'] = 'Ce courriel est déjà utilisé.';
            }
        }

        // Téléphone
        if ($data['phone'] && !preg_match('/^[0-9 ()+-]{10,30}$/', $data['phone'])) {
            $errors['phone'] = 'Entrez un numéro de téléphone valide (ex. 514-555-0101).';
        }

        // Date de naissance
        if ($data['birth_date']) {
            $date = \DateTime::createFromFormat('Y-m-d', $data['birth_date']);
            if (!$date || $date->format('Y-m-d') !== $data['birth_date'] || $date > new \DateTime()) {
                $errors['birth_date'] = 'Entrez une date de naissance valide.';
            }
        }

        // Code postal canadien
        if ($data['postal_code'] && !preg_match('/^[A-Za-z][0-9][A-Za-z] ?[0-9][A-Za-z][0-9]$/', $data['postal_code'])) {
            $errors['postal_code'] = 'Entrez un code postal valide (ex. H2J 2K8).';
        }

        // Province et ville vont ensemble
        if ($data['province_id'] && !$data['city_id']) {
            $errors['city_id'] = 'Choisissez une ville.';
        } elseif ($data['city_id']) {
            $cityModel = new City;
            $city = ctype_digit($data['city_id']) ? $cityModel->selectId($data['city_id']) : false;
            if (!$city || $city['province_id'] != $data['province_id']) {
                $errors['city_id'] = 'Choisissez une ville de cette province.';
            }
        }

        return $errors;
    }

    // Affiche le formulaire
    private function renderForm($user, $errors = []) {
        $provinceModel = new Province;
        $cityModel = new City;

        View::render('account/edit', [
            'user' => $user,
            'errors' => $errors,
            'provinces' => $provinceModel->select('name'),
            'cities' => $cityModel->select('name')
        ]);
    }

    // POST /api/account/password/validate
    public function validatePassword() {
        $data = json_decode(file_get_contents('php://input'), true);
        $password = $data['password'] ?? '';
        if (!is_string($password)) {
            $password = '';
        }

        // Mêmes règles que Validator
        $criteria = [
            'length' => mb_strlen($password) >= 8,
            'uppercase' => preg_match('/[A-Z]/', $password) === 1,
            'digit' => preg_match('/[0-9]/', $password) === 1
        ];

        header('Content-Type: application/json; charset=utf-8');
        echo json_encode([
            'valid' => !in_array(false, $criteria),
            'criteria' => $criteria
        ]);
    }
}