<?php

namespace App\Models;

use App\Models\CRUD;

class Review extends CRUD {
    protected $table = 'reviews';
    protected $primaryKey = 'id';

    // Les avis d'une crèmerie, du plus récent au plus ancien, avec le nom de l'auteur
    public function selectByShop($shopId) {
        $sql = "SELECT r.*, u.first_name, u.last_name
                FROM reviews r
                INNER JOIN users u ON u.id = r.user_id
                WHERE r.shop_id = :shop_id
                ORDER BY r.created_at DESC";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':shop_id', $shopId);
        $stmt->execute();
        return $stmt->fetchAll();
    }
}