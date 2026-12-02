<?php

namespace App\Models;

use App\Models\CRUD;

class Shop extends CRUD {
    protected $table = 'shops';
    protected $primaryKey = 'id';

    // Liste des crèmeries pour l'accueil, avec la ville, la province,
    // la première image, la note moyenne et les catégories
    public function search() {
        $sql = "SELECT s.id, s.name, s.description, s.address,
                       c.name AS city_name,
                       p.name AS province_name,
                       i.image_url,
                       i.caption AS image_caption,
                       (SELECT AVG(r.rating) FROM reviews r WHERE r.shop_id = s.id) AS average_rating,
                       (SELECT GROUP_CONCAT(cat.name ORDER BY cat.name SEPARATOR ', ')
                          FROM shop_categories sc
                          INNER JOIN categories cat ON cat.id = sc.category_id
                         WHERE sc.shop_id = s.id) AS categories
                FROM shops s
                INNER JOIN cities c ON c.id = s.city_id
                INNER JOIN provinces p ON p.id = c.province_id
                LEFT JOIN shop_images i ON i.shop_id = s.id AND i.position = 1
                ORDER BY s.name";
        $stmt = $this->query($sql);
        return $stmt->fetchAll();
    }
    // Une seule crèmerie pour sa fiche, avec la ville, la province et la note moyenne
    public function selectDetail($id) {
        $sql = "SELECT s.,
                       c.name AS city_name,
                       p.name AS province_name,
                       (SELECT AVG(r.rating) FROM reviews r WHERE r.shop_id = s.id) AS average_rating
                FROM shops s
                INNER JOIN cities c ON c.id = s.city_id
                INNER JOIN provinces p ON p.id = c.province_id
                WHERE s.id = :id";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':id', $id);
        $stmt->execute();
        return $stmt->fetch();
    }
}