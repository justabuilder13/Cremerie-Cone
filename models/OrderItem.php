<?php

namespace App\Models;

use App\Models\CRUD;

class OrderItem extends CRUD {
    protected $table = 'order_items';
    protected $primaryKey = 'order_id';
    protected $fillable = ['order_id', 'product_id', 'quantity', 'unit_price'];

    // Articles d'une commande, avec le produit et la crèmerie
    public function selectByOrder($orderId) {
        $sql = "SELECT oi.quantity, oi.unit_price,
                       oi.quantity * oi.unit_price AS subtotal,
                       p.name AS product_name,
                       s.id AS shop_id, s.name AS shop_name
                FROM order_items oi
                JOIN products p ON p.id = oi.product_id
                JOIN shops s ON s.id = p.shop_id
                WHERE oi.order_id = :order_id
                ORDER BY s.name, p.name";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':order_id', $orderId);
        $stmt->execute();
        return $stmt->fetchAll();
    }
}