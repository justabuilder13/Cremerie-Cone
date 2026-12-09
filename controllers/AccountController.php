<?php

namespace App\Controllers;

class AccountController {

    // POST /api/account/password/validate : critères du mot de passe
    public function validatePassword() {
        $data = json_decode(file_get_contents('php://input'), true);
        $password = $data['password'] ?? '';
        if (!is_string($password)) {
            $password = '';
        }

        // Mêmes règles que Validator::password()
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