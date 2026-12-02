<?php

namespace App\Models;

use App\Models\CRUD;

class Category extends CRUD {
    protected $table = 'categories';
    protected $primaryKey = 'id';

    // Les catégories d'une crèmerie (passe par la table de liaison shop_categories)
    public function selectByShop($shopId) {
        $sql = "SELECT c.*
                FROM categories c
                INNER JOIN shop_categories sc ON sc.category_id = c.id
                WHERE sc.shop_id = :shop_id
                ORDER BY c.name";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':shop_id', $shopId);
        $stmt->execute();
        return $stmt->fetchAll();
    }
}