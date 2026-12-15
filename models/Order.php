<?php

namespace App\Models;

use App\Models\CRUD;

class Order extends CRUD {
    protected $table = 'orders';
    protected $primaryKey = 'id';
    protected $fillable = ['user_id', 'order_number', 'status'];

    // Mes commandes, avec le nombre d'articles et le total (la plus récente en premier)
    public function selectByUser($userId) {
        $sql = "SELECT o.id, o.order_number, o.status, o.created_at,
                       SUM(oi.quantity) AS item_count,
                       SUM(oi.quantity * oi.unit_price) AS total
                FROM orders o
                JOIN order_items oi ON oi.order_id = o.id
                WHERE o.user_id = :user_id
                GROUP BY o.id
                ORDER BY o.created_at DESC";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':user_id', $userId);
        $stmt->execute();
        return $stmt->fetchAll();
    }
}
