<?php
// Cookie de session protégé
// httponly, pas de javascript
// samesite, on l'envoie pas quand y'a un autre formulaire envoyé dans notre site
session_set_cookie_params([
    'httponly' => true,
    'samesite' => 'Lax',
    'secure' => !empty($_SERVER['HTTPS'])
]);
session_start();

require_once 'vendor/autoload.php';
require_once 'config.php';
require_once 'routes/web.php';