<?php

namespace App\Controllers;

use App\Models\Shop;
use App\Providers\View;

class HomeController {

    // Affiche la page d'accueil avec la liste des crèmeries
    public function index() {
        $shop = new Shop;
        $shops = $shop->select('name');
        View::render('home', ['shops' => $shops]);
    }
}