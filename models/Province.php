<?php

namespace App\Models;

use App\Models\CRUD;

class Province extends CRUD {
    protected $table = 'provinces';
    protected $primaryKey = 'id';

    // Provinces qui ont des crèmeries
    public function selectWithShops() {
        $sql = "SELECT DISTINCT p.*
                FROM provinces p
                INNER JOIN cities c ON c.province_id = p.id
                INNER JOIN shops s ON s.city_id = c.id
                ORDER BY p.name";
        $stmt = $this->query($sql);
        return $stmt->fetchAll();
    }
}