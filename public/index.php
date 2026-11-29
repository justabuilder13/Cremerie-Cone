<?php

spl_autoload_register(function (string $class) {
    $folders = ['Core', 'Controllers', 'Models'];

    foreach ($folders as $folder) {
        $file = DIR . '/../app/' . $folder . '/' . $class . '.php';

        if (file_exists($file)) {
            require $file;
            return;
        }
    }
});

$router = new Router();

$router->get('/', [HomeController::class, 'index']);
$router->get('/shops/{id}', [ShopController::class, 'show']);
$router->get('/login', [AuthController::class, 'showLogin']);

$router->dispatch($_SERVER['REQUEST_METHOD'], $_SERVER['REQUEST_URI']);