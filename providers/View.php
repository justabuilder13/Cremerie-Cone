<?php

namespace App\Providers;

use Twig\Loader\FilesystemLoader;
use Twig\Environment;

class View {

    // Affiche une vue Twig
    static public function render(string $template, $data = []) {
        $loader = new FilesystemLoader('views');
        $twig = new Environment($loader);
        $twig->addGlobal('asset', ASSET);
        $twig->addGlobal('base', BASE);
        $twig->addGlobal('session', $_SESSION);
        if (isset($_SESSION['fingerPrint']) and $_SESSION['fingerPrint'] == md5($_SERVER['HTTP_USER_AGENT'] . $_SERVER['REMOTE_ADDR'])) {
            $guest = false;
        } else {
            $guest = true;
        }
        $twig->addGlobal('guest', $guest);

        // Le message flash s'affiche une seule fois
        unset($_SESSION['flash']);

        echo $twig->render($template . '.php', $data);
    }

    // Redirige vers une autre page
    static public function redirect(string $url) {
        header('location:' . BASE . '/' . $url);
    }
}