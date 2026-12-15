<?php

namespace App\Controllers;

use App\Models\Order;
use App\Models\OrderItem;
use App\Providers\View;
use App\Providers\Auth;

class OrderController {

    // Mes commandes
    public function index() {
        Auth::session();

        // Toujours MES commandes : l'id vient de la session
        $orderModel = new Order;
        $orders = $orderModel->selectByUser($_SESSION['user_id']);

        View::render('order/index', ['orders' => $orders]);
    }

    // Détail d'une commande
    public function show($id) {
        Auth::session();

        $orderModel = new Order;
        $order = $orderModel->selectId($id);

        if (!$order) {
            http_response_code(404);
            return View::render('error', ['msg' => 'Cette commande n\'existe pas.']);
        }

        // La commande doit être à moi
        if ($order['user_id'] != $_SESSION['user_id']) {
            http_response_code(403);
            return View::render('error', ['msg' => 'Vous n\'avez pas accès à cette commande.']);
        }

        $itemModel = new OrderItem;
        $items = $itemModel->selectByOrder($id);

        // Total de la commande
        $total = 0;
        foreach ($items as $item) {
            $total += $item['subtotal'];
        }

        View::render('order/show', [
            'order' => $order,
            'items' => $items,
            'total' => $total
        ]);
    }
}