{% if shops %}
    <p class="shop-count">
        {{ shops|length }}
        {% if shops|length == 1 %}crèmerie trouvée{% else %}crèmeries trouvées{% endif %}
    </p>

    <ol class="shop-list{% if manage is defined or favorites is defined %} shop-list--manage{% endif %}">
        {% for shop in shops %}
            <li>
                <article class="shop-card">
                    {% if shop.image_url %}
                        <figure class="shop-card__image">
                            <a href="{{ base }}/shops/{{ shop.id }}" aria-label="Découvrir {{ shop.name }}" tabindex="-1">
                                <img src="{{ shop.image_url }}" alt="{{ shop.image_caption }}" loading="lazy" decoding="async">
                            </a>
                            <figcaption>{{ shop.image_caption }}</figcaption>
                        </figure>
                    {% endif %}

                    <div class="shop-card__body">
                        <div class="shop-card__heading">
                            <h2>
                                <a href="{{ base }}/shops/{{ shop.id }}">{{ shop.name }}</a>
                            </h2>

                            {% if shop.average_rating %}
                                <p class="shop-card__rating">
                                    <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
                                        <path d="m12 2.5 2.94 5.96 6.58.96-4.76 4.64 1.12 6.55L12 17.52l-5.88 3.09 1.12-6.55L2.48 9.42l6.58-.96L12 2.5Z"/>
                                    </svg>
                                    <span class="shop-card__sr-only">Note moyenne :</span>
                                    <span>{{ shop.average_rating|number_format(1, ',') }}</span>
                                    <span class="shop-card__rating-max">/ 5</span>
                                </p>
                            {% endif %}
                        </div>

                        <div class="shop-card__address">
                            <address>
                                {{ shop.address }}<br>
                                {{ shop.city_name }}, {{ shop.province_name }}
                            </address>
                            {% if shop.distance is defined %}
                                <p>À {{ shop.distance|number_format(1, ',', ' ') }} km</p>
                            {% endif %}
                        </div>

                        {% if shop.description %}
                            <p class="shop-card__description">{{ shop.description }}</p>
                        {% endif %}

                        {% if shop.categories %}
                            <ul class="shop-card__categories" aria-label="Catégories">
                                {% for category in shop.categories|split(', ') %}
                                    <li>{{ category }}</li>
                                {% endfor %}
                            </ul>
                        {% endif %}

                        {% if manage is defined %}
                            <a class="button button--secondary shop-card__edit" href="{{ base }}/shops/{{ shop.id }}/edit">Modifier</a>
                        {% endif %}

                        {% if favorites is defined %}
                            <form class="favorite-form shop-card__edit" method="post" action="{{ base }}/shops/{{ shop.id }}/favorite/delete" data-remove-card>
                                <input type="hidden" name="from" value="favorites">
                                <button class="button button--secondary" type="submit">Retirer des favoris</button>
                                <p class="favorite-message" role="status"></p>
                            </form>
                        {% endif %}
                    </div>
                </article>
            </li>
        {% endfor %}
    </ol>
{% elseif favorites is defined %}
    <div class="shop-empty">
        <h2>Aucun favori pour l’instant</h2>
        <p>Ajoutez des crèmeries à vos favoris à partir de leur fiche.</p>
        <a href="{{ base }}/">Voir toutes les crèmeries</a>
    </div>
{% elseif manage is defined %}
    <div class="shop-empty">
        <h2>Vous n’avez pas encore de crèmerie</h2>
        <a href="{{ base }}/shops/create">Ajouter une crèmerie</a>
    </div>
{% else %}
    <div class="shop-empty">
        <h2>Aucune crèmerie trouvée</h2>
        <p>Essayez une autre ville ou retirez quelques filtres.</p>
        <a href="{{ base }}/">Voir toutes les crèmeries</a>
    </div>
{% endif %}