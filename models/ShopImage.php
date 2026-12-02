<?php

namespace App\Models;

use App\Models\CRUD;

class ShopImage extends CRUD {
    protected $table = 'shop_images';
    protected $primaryKey = 'id';

    // Les images d'une crèmerie, dans l'ordre choisi (position)
    public function selectByShop($shopId) {
        $sql = "SELECT * FROM shop_images WHERE shop_id = :shop_id ORDER BY position";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':shop_id', $shopId);
        $stmt->execute();
        return $stmt->fetchAll();
    }
}