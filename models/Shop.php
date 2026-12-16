<?php

namespace App\Models;

use App\Models\CRUD;

class Shop extends CRUD {
    protected $table = 'shops';
    protected $primaryKey = 'id';
    protected $fillable = ['owner_id', 'city_id', 'name', 'description', 'address'];

    // Liste des crèmeries avec filtres (nom, province, ville, catégories) et tri (nom, note, plus récent, proximité)
    public function search($filters = []) {
        $sql = "SELECT s.id, s.name, s.description, s.address,
                       c.name AS city_name,
                       p.name AS province_name,
                       i.image_url,
                       i.caption AS image_caption,
                       COALESCE(s.latitude, c.latitude) AS latitude,
                       COALESCE(s.longitude, c.longitude) AS longitude,
                       (SELECT AVG(r.rating) FROM reviews r WHERE r.shop_id = s.id) AS average_rating,
                       (SELECT GROUP_CONCAT(cat.name ORDER BY cat.name SEPARATOR ', ')
                          FROM shop_categories sc
                          INNER JOIN categories cat ON cat.id = sc.category_id
                         WHERE sc.shop_id = s.id) AS categories
                FROM shops s
                INNER JOIN cities c ON c.id = s.city_id
                INNER JOIN provinces p ON p.id = c.province_id
                LEFT JOIN shop_images i ON i.shop_id = s.id AND i.position = 1
                WHERE 1 = 1";
        $params = [];

        // Nom
        if (!empty($filters['search'])) {
            $sql .= " AND s.name LIKE :search";
            $params[':search'] = '%' . $filters['search'] . '%';
        }

        // Province
        if (!empty($filters['province_id'])) {
            $sql .= " AND c.province_id = :province_id";
            $params[':province_id'] = $filters['province_id'];
        }

        // Ville
        if (!empty($filters['city_id'])) {
            $sql .= " AND s.city_id = :city_id";
            $params[':city_id'] = $filters['city_id'];
        }

        // Propriétaire
        if (!empty($filters['owner_id'])) {
            $sql .= " AND s.owner_id = :owner_id";
            $params[':owner_id'] = $filters['owner_id'];
        }

        // Mes favoris
        if (!empty($filters['favorite_of'])) {
            $sql .= " AND EXISTS (SELECT 1 FROM favorites f WHERE f.shop_id = s.id AND f.user_id = :favorite_of)";
            $params[':favorite_of'] = $filters['favorite_of'];
        }

        // Catégories
        if (!empty($filters['categories'])) {
            foreach ($filters['categories'] as $index => $categoryId) {
                $sql .= " AND EXISTS (SELECT 1 FROM shop_categories sc2
                                      WHERE sc2.shop_id = s.id AND sc2.category_id = :category$index)";
                $params[":category$index"] = $categoryId;
            }
        }

        // Tri
        $sort = $filters['sort'] ?? 'name';
        if ($sort == 'rating') {
            $sql .= " ORDER BY average_rating DESC, s.name";
        } elseif ($sort == 'newest') {
            $sql .= " ORDER BY s.created_at DESC";
        } else {
            $sql .= " ORDER BY s.name";
        }

        $stmt = $this->prepare($sql);
        foreach ($params as $key => $value) {
            $stmt->bindValue($key, $value);
        }
        $stmt->execute();
        $shops = $stmt->fetchAll(\PDO::FETCH_ASSOC);

        // Proximité
        if ($sort == 'proximity') {
            foreach ($shops as $index => $shop) {
                $shops[$index]['distance'] = self::distance($filters['latitude'], $filters['longitude'], $shop['latitude'], $shop['longitude']);
            }
            usort($shops, fn($a, $b) => $a['distance'] <=> $b['distance']);
        }

        return $shops;
    }

    // Distance en km entre deux points (formule de Haversine)
    static public function distance($lat1, $lon1, $lat2, $lon2) {
        $earthRadius = 6371;
        $dLat = deg2rad($lat2 - $lat1);
        $dLon = deg2rad($lon2 - $lon1);
        $a = sin($dLat / 2) ** 2 + cos(deg2rad($lat1)) * cos(deg2rad($lat2)) * sin($dLon / 2) ** 2;
        return $earthRadius * 2 * atan2(sqrt($a), sqrt(1 - $a));
    }

    // Filtres valides de l'URL
    static public function cleanFilters($get) {
        $filters = [];

        if (!empty($get['search']) && is_string($get['search'])) {
            $filters['search'] = trim($get['search']);
        }
        if (!empty($get['province_id']) && is_string($get['province_id']) && ctype_digit($get['province_id'])) {
            $filters['province_id'] = (int) $get['province_id'];
        }
        if (!empty($get['city_id']) && is_string($get['city_id']) && ctype_digit($get['city_id'])) {
            $filters['city_id'] = (int) $get['city_id'];
        }
        if (!empty($get['categories']) && is_array($get['categories'])) {
            foreach ($get['categories'] as $categoryId) {
                if (is_string($categoryId) && ctype_digit($categoryId)) {
                    $filters['categories'][] = (int) $categoryId;
                }
            }
        }
        if (isset($get['sort']) && in_array($get['sort'], ['name', 'rating', 'newest', 'proximity'])) {
            $filters['sort'] = $get['sort'];
        }

        // Position du visiteur
        $latitude = filter_var($get['latitude'] ?? '', FILTER_VALIDATE_FLOAT);
        $longitude = filter_var($get['longitude'] ?? '', FILTER_VALIDATE_FLOAT);
        if ($latitude !== false && $longitude !== false && abs($latitude) <= 90 && abs($longitude) <= 180) {
            $filters['latitude'] = $latitude;
            $filters['longitude'] = $longitude;
        }

        // Pas de position, on trie par nom
        if (($filters['sort'] ?? '') == 'proximity' && !isset($filters['latitude'])) {
            unset($filters['sort']);
        }

        return $filters;
    }

    // Fiche d'une crèmerie
    public function selectDetail($id) {
        $sql = "SELECT s.*,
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