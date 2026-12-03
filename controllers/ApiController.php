<?php

namespace App\Controllers;

use App\Models\Shop;

class ApiController {

    // GET /api/stores
    public function stores() {
        $filters = Shop::cleanFilters($_GET);

        $shop = new Shop;
        $shops = $shop->search($filters);

        header('Content-Type: application/json; charset=utf-8');
        echo json_encode(['shops' => $shops]);
    }
}