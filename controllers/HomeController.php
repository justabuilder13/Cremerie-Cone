<?php

namespace App\Controllers;

use App\Providers\View;

class HomeController {

    // Affiche la page d'accueil
    public function index() {
        View::render('home');
    }
}