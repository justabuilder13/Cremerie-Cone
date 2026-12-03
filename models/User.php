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

    // Vérifie le courriel et le mot de passe, puis ouvre la session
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