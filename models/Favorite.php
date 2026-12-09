<?php

namespace App\Models;

use App\Models\CRUD;

class Favorite extends CRUD {
    protected $table = 'favorites';
    protected $primaryKey = 'user_id';
    protected $fillable = ['user_id', 'shop_id'];

    // Vrai si la crèmerie est dans mes favoris
    public function exists($userId, $shopId) {
        $sql = "SELECT 1 FROM favorites WHERE user_id = :user_id AND shop_id = :shop_id";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':user_id', $userId);
        $stmt->bindValue(':shop_id', $shopId);
        $stmt->execute();
        return $stmt->fetch() !== false;
    }

    // Retire une crèmerie de mes favoris
    public function remove($userId, $shopId) {
        $sql = "DELETE FROM favorites WHERE user_id = :user_id AND shop_id = :shop_id";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':user_id', $userId);
        $stmt->bindValue(':shop_id', $shopId);
        return $stmt->execute();
    }
}