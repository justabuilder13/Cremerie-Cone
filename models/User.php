<?php

namespace App\Models;

use App\Models\CRUD;

class User extends CRUD {
    protected $table = 'users';
    protected $primaryKey = 'id';
    protected $fillable = ['first_name', 'last_name', 'email', 'password_hash', 'role'];

    // Hache le mot de passe
    public function hashPassword($password) {
        return password_hash($password, PASSWORD_BCRYPT, ['cost' => 10]);
    }

    // Mon profil
    public function selectProfile($id) {
        $sql = "SELECT u.id, u.first_name, u.last_name, u.email,
                       p.phone, p.address, p.birth_date, p.postal_code, p.city_id,
                       c.name AS city_name, c.province_id, pr.name AS province_name
                FROM users u
                LEFT JOIN customer_profiles p ON p.user_id = u.id
                LEFT JOIN cities c ON c.id = p.city_id
                LEFT JOIN provinces pr ON pr.id = c.province_id
                WHERE u.id = :id";
        $stmt = $this->prepare($sql);
        $stmt->bindValue(':id', $id);
        $stmt->execute();
        return $stmt->fetch();
    }

    // Vérifie le courriel et le mot de passe
    public function checkUser($email, $password) {
        $user = $this->unique('email', $email);

        if ($user && password_verify($password, $user['password_hash'])) {
            session_regenerate_id(true);
            $_SESSION['user_id'] = $user['id'];
            $_SESSION['user_name'] = $user['first_name'];
            $_SESSION['user_role'] = $user['role'];
            $_SESSION['fingerPrint'] = md5($_SERVER['HTTP_USER_AGENT'] . $_SERVER['REMOTE_ADDR']);
            return true;
        }

        return false;
    }
}