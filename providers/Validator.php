<?php

namespace App\Providers;

class Validator {

    private $errors = array();
    private string $key;
    private string $value;
    private string $name;

    public function field(string $key, string $value, $name = null) {
        $this->key = $key;
        $this->value = $value;
        if ($name == null) {
            $this->name = ucfirst($key);
        } else {
            $this->name = ucfirst($name);
        }
        return $this;
    }

    // Règles
    public function required() {
        if (empty($this->value)) {
            $this->errors[$this->key] = "Le champ $this->name est obligatoire.";
        }
        return $this;
    }

    public function min(int $length) {
        if (mb_strlen($this->value) < $length) {
            $this->errors[$this->key] = "Le champ $this->name doit contenir au moins $length caractères.";
        }
        return $this;
    }

    public function max(int $length) {
        if (mb_strlen($this->value) > $length) {
            $this->errors[$this->key] = "Le champ $this->name doit contenir au plus $length caractères.";
        }
        return $this;
    }

    public function int() {
        if (!filter_var($this->value, FILTER_VALIDATE_INT)) {
            $this->errors[$this->key] = "Le champ $this->name doit être un nombre entier.";
        }
        return $this;
    }

    public function email() {
        if (!empty($this->value) && !filter_var($this->value, FILTER_VALIDATE_EMAIL)) {
            $this->errors[$this->key] = "Le format du champ $this->name est invalide.";
        }
        return $this;
    }

    // Adresse qui commence par http:// ou https://
    public function url() {
        if (!empty($this->value) && (!filter_var($this->value, FILTER_VALIDATE_URL) || !preg_match('/^https?:\/\//', $this->value))) {
            $this->errors[$this->key] = "Le champ $this->name doit être une adresse URL valide (https://...).";
        }
        return $this;
    }

    public function unique(string $model) {
        $model = 'App\\Models\\' . $model;
        $model = new $model;
        $unique = $model->unique($this->key, $this->value);
        if ($unique) {
            $this->errors[$this->key] = "Ce $this->name est déjà utilisé.";
        }
        return $this;
    }

    // Pareil à une autre valeur (confirmation du mot de passe)
    public function match(string $other) {
        if ($this->value !== $other) {
            $this->errors[$this->key] = "Les mots de passe ne correspondent pas.";
        }
        return $this;
    }   

    // Au moins 8 caractères, une majuscule et un chiffre
    public function password() {
        if (mb_strlen($this->value) < 8 || !preg_match('/[A-Z]/', $this->value) || !preg_match('/[0-9]/', $this->value)) {
            $this->errors[$this->key] = "Le mot de passe doit contenir au moins 8 caractères, une lettre majuscule et un chiffre.";
        }
        return $this;
    }
    
    // Fin des règles
    public function isSuccess() {
        if (empty($this->errors)) return true;
    }

    public function getErrors() {
        if (!$this->isSuccess()) return $this->errors;
    }
}