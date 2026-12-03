<?php

namespace App\Providers;

use App\Providers\View;

class Auth {

    // Vérifie que l'utilisateur est connecté
    static public function session() {
        if (isset($_SESSION['fingerPrint']) and $_SESSION['fingerPrint'] == md5($_SERVER['HTTP_USER_AGENT'] . $_SERVER['REMOTE_ADDR'])) {
            return true;
        } else {
            View::redirect('login');
            exit;
        }
    }

    // Vérifie le rôle de l'utilisateur
    static public function role(string $role) {
        if (isset($_SESSION['user_role']) and $_SESSION['user_role'] == $role) {
            return true;
        } else {
            View::redirect('login');
            exit;
        }
    }
}