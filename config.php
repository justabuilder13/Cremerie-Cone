<?php

// BASE : préfixe des URL si le site est dans un sous-dossier. Vide chez nous.
define('BASE', '');

// ASSET : chemin URL vers le dossier public (css, js, images, polices).
define('ASSET', '/public');

// Connexion à la BD : les variables de Docker en local, sinon le fichier .env (en ligne)
$env = file_exists(__DIR__ . '/.env') ? parse_ini_file(__DIR__ . '/.env') : [];
define('DB_HOST', getenv('DB_HOST') ?: ($env['DB_HOST'] ?? 'localhost'));
define('DB_NAME', getenv('DB_NAME') ?: ($env['DB_NAME'] ?? ''));
define('DB_USER', getenv('DB_USER') ?: ($env['DB_USER'] ?? ''));
define('DB_PASS', getenv('DB_PASS') ?: ($env['DB_PASS'] ?? ''));