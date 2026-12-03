<?php

namespace App\Models;

use App\Models\CRUD;

class City extends CRUD {
    protected $table = 'cities';
    protected $primaryKey = 'id';

    // Villes qui ont des crèmeries
    public function selectWithShops() {
        $sql = "SELECT DISTINCT c.*
                FROM cities c
                INNER JOIN shops s ON s.city_id = c.id
                ORDER BY c.name";
        $stmt = $this->query($sql);
        return $stmt->fetchAll();
    }
}