<?php

namespace App\Controllers;

use App\Models\Shop;
use App\Models\Province;
use App\Models\City;

class ApiController {

    // GET /api/stores
    public function stores() {
        $filters = Shop::cleanFilters($_GET);

        $shop = new Shop;
        $shops = $shop->search($filters);

        header('Content-Type: application/json; charset=utf-8');
        echo json_encode(['shops' => $shops]);
    }

    // POST /api/cities
    public function cities() {
        $data = json_decode(file_get_contents('php://input'), true);
        $provinceId = $data['province_id'] ?? '';

        header('Content-Type: application/json; charset=utf-8');

        $provinceModel = new Province;
        if (!filter_var($provinceId, FILTER_VALIDATE_INT) || !$provinceModel->selectId($provinceId)) {
            http_response_code(422);
            echo json_encode(['error' => 'Cette province n\'existe pas.']);
            return;
        }

        $cityModel = new City;
        echo json_encode(['cities' => $cityModel->selectByProvince($provinceId)]);
    }
}