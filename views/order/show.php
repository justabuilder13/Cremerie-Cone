{{ include('layouts/header.php', {title: 'Commande ' ~ order.order_number}) }}

<section class="order-page" aria-labelledby="order-title">
    <p><a class="order-back" href="{{ base }}/orders">Retour à mes commandes</a></p>

    <div class="order-card__heading">
        <h1 id="order-title">Commande {{ order.order_number }}</h1>
        <p class="order-status order-status--{{ order.status }}">{{ order.status == 'paid' ? 'Payée' : 'Annulée' }}</p>
    </div>
    <p class="auth-lead">Passée le {{ order.created_at|date('d/m/Y à H:i') }}</p>

    <div class="order-table">
        <table>
            <thead>
                <tr>
                    <th scope="col">Produit</th>
                    <th scope="col" class="number">Prix unitaire</th>
                    <th scope="col" class="number">Quantité</th>
                    <th scope="col" class="number">Sous-total</th>
                </tr>
            </thead>
            <tbody>
                {% for item in items %}
                    <tr>
                        <td>
                            {{ item.product_name }}<br>
                            <a href="{{ base }}/shops/{{ item.shop_id }}">{{ item.shop_name }}</a>
                        </td>
                        <td class="number">{{ item.unit_price|number_format(2, ',', ' ') }} $</td>
                        <td class="number">{{ item.quantity }}</td>
                        <td class="number">{{ item.subtotal|number_format(2, ',', ' ') }} $</td>
                    </tr>
                {% endfor %}
            </tbody>
            <tfoot>
                <tr>
                    <th scope="row" colspan="3">Total</th>
                    <td class="number">{{ total|number_format(2, ',', ' ') }} $</td>
                </tr>
            </tfoot>
        </table>
    </div>
</section>

{{ include('layouts/footer.php') }}