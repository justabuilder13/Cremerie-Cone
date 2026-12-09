<?php

namespace App\Models;

use App\Models\CRUD;

class ShopImage extends CRUD {
    protected $table = 'shop_images';
    protected $primaryKey = 'id';
    protected $fillable = ['shop_id', 'image_url', 'caption', 'position'];

    // Les images d'une crèmerie
    public function selectByShop($shopId) {
        $sql = "SELECT * FROM shop_images WHERE shop_id = :shop_id ORDER BY position";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':shop_id', $shopId);
        $stmt->execute();
        return $stmt->fetchAll();
    }

    // Supprime toutes les images d'une crèmerie
    public function deleteByShop($shopId) {
        $sql = "DELETE FROM shop_images WHERE shop_id = :shop_id";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':shop_id', $shopId);
        return $stmt->execute();
    }
}