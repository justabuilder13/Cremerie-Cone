<?php

namespace App\Models;

use App\Models\CRUD;

class Review extends CRUD {
    protected $table = 'reviews';
    protected $primaryKey = 'id';
    protected $fillable = ['user_id', 'shop_id', 'rating', 'comment'];

    // Les avis d'une crèmerie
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

    // Vrai si j'ai déjà donné mon avis
    public function exists($userId, $shopId) {
        $sql = "SELECT 1 FROM reviews WHERE user_id = :user_id AND shop_id = :shop_id";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':user_id', $userId);
        $stmt->bindValue(':shop_id', $shopId);
        $stmt->execute();
        return $stmt->fetch() !== false;
    }
}