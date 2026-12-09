<?php

namespace App\Models;

use App\Models\CRUD;

// Table de liaison entre les crèmeries et les catégories
class ShopCategory extends CRUD {
    protected $table = 'shop_categories';
    protected $primaryKey = 'shop_id';
    protected $fillable = ['shop_id', 'category_id'];

    // Supprime toutes les catégories d'une crèmerie
    public function deleteByShop($shopId) {
        $sql = "DELETE FROM shop_categories WHERE shop_id = :shop_id";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':shop_id', $shopId);
        return $stmt->execute();
    }
}