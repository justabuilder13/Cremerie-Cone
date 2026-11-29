<?php

namespace App\Routes;

use App\Providers\View;

// Routeur du cours, adapté pour accepter les URL avec un id (ex. /shops/12).
class Route {

    private static $routes = [];

    static public function get(string $url, string $controller): void {
        self::$routes[] = ['url' => $url, 'controller' => $controller, 'method' => 'GET'];
    }

    static public function post(string $url, string $controller): void {
        self::$routes[] = ['url' => $url, 'controller' => $controller, 'method' => 'POST'];
    }

    static public function dispatch() {
        $url = $_SERVER['REQUEST_URI'];
        $urlSegments = explode('?', $url);
        $urlPath = $urlSegments[0];
        $method = $_SERVER['REQUEST_METHOD'];

        foreach (self::$routes as $route) {
            $params = self::match(BASE . $route['url'], $urlPath);

            if ($params !== false && $route['method'] == $method) {
                // 'ShopController@show' → contrôleur ShopController, méthode show
                $controllerSegments = explode('@', $route['controller']);
                $controllerName = 'App\\Controllers\\' . $controllerSegments[0];
                $methodName = $controllerSegments[1];

                $controllerInstance = new $controllerName();

                // En POST, on envoie les données du formulaire en premier, puis l'id
                if ($method == 'POST') {
                    $controllerInstance->$methodName($_POST, ...$params);
                } else {
                    $controllerInstance->$methodName(...$params);
                }
                return;
            }
        }

        http_response_code(404);
        View::render('error', ['msg' => 'Page introuvable']);
    }

    // Ajout au code du cours : compare la route ('/shops/{id}') avec l'URL ('/shops/12').
    // Retourne l'id trouvé (ex. ['12']) si ça correspond, sinon false.
    static private function match(string $routeUrl, string $urlPath) {
        $routeParts = explode('/', $routeUrl);
        $urlParts = explode('/', $urlPath);

        if (count($routeParts) != count($urlParts)) {
            return false;
        }

        $params = [];

        foreach ($routeParts as $i => $part) {
            if ($part == '{id}') {
                if (!ctype_digit($urlParts[$i])) {
                    return false;
                }
                $params[] = $urlParts[$i];
            } elseif ($part != $urlParts[$i]) {
                return false;
            }
        }

        return $params;
    }
}