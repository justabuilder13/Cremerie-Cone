{{ include('layouts/header.php', {title: 'Mes commandes'}) }}

<section class="order-page" aria-labelledby="orders-title">
    <h1 id="orders-title">Mes commandes</h1>

    {% if orders is empty %}
        <div class="shop-empty">
            <h2>Aucune commande</h2>
            <p>Vos commandes apparaîtront ici.</p>
            <a href="{{ base }}/">Découvrir les crèmeries</a>
        </div>
    {% else %}
        <p class="shop-count">{{ orders|length }} {{ orders|length == 1 ? 'commande' : 'commandes' }}</p>

        <ol class="order-list">
            {% for order in orders %}
                <li>
                    <article class="order-card">
                        <div class="order-card__heading">
                            <h2><a href="{{ base }}/orders/{{ order.id }}">Commande {{ order.order_number }}</a></h2>
                            <p class="order-status order-status--{{ order.status }}">{{ order.status == 'paid' ? 'Payée' : 'Annulée' }}</p>
                        </div>

                        <p class="order-card__meta">
                            Passée le {{ order.created_at|date('d/m/Y') }}<br>
                            {{ order.item_count }} {{ order.item_count == 1 ? 'article' : 'articles' }}
                        </p>

                        <p class="order-card__total">{{ order.total|number_format(2, ',', ' ') }} $</p>
                    </article>
                </li>
            {% endfor %}
        </ol>
    {% endif %}
</section>

{{ include('layouts/footer.php') }}