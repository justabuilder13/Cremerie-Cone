{{ include('layouts/header.php', {title: shop.name}) }}

<div class="shop-page">
    <div class="shop-toolbar">
        <a class="shop-back" href="{{ base }}/">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true"><path d="m14 6-6 6 6 6M8 12h13" /></svg>
            Toutes les crèmeries
        </a>
        {% if session.user_id is defined and session.user_id == shop.owner_id %}
            <a class="shop-edit" href="{{ base }}/shops/{{ shop.id }}/edit">Modifier la crèmerie</a>
        {% endif %}
    </div>

    <article class="shop-detail" aria-labelledby="shop-title">
        <header class="shop-heading">
            <div>
                <h1 id="shop-title">{{ shop.name }}</h1>
            </div>
            {% if reviews %}
                <a class="shop-rating" href="#avis" aria-label="Note moyenne : {{ shop.average_rating|number_format(1, ',') }} sur 5. Lire les {{ reviews|length }} avis.">
                    <span class="shop-rating__value"><span aria-hidden="true">★</span> {{ shop.average_rating|number_format(1, ',') }}<small>/5</small></span>
                    <span>{{ reviews|length }} avis</span>
                </a>
            {% else %}
                <a class="shop-rating shop-rating--new" href="#avis">Aucun avis pour l’instant</a>
            {% endif %}
        </header>

        <div class="shop-layout">
            <section class="shop-gallery" aria-label="Photos de {{ shop.name }}">
                {% if images %}
                    <ul class="shop-gallery__grid" data-count="{{ images|length }}">
                        {% for image in images %}
                            <li>
                                <figure>
                                    <a class="shop-photo" href="{{ image.image_url }}" target="_blank" rel="noopener noreferrer" aria-label="Agrandir la photo : {{ image.caption ?: shop.name }} (nouvel onglet)">
                                        <img src="{{ image.image_url }}" alt="{{ image.caption ?: 'Photo de ' ~ shop.name }}" {% if loop.first %}loading="eager" fetchpriority="high"{% else %}loading="lazy"{% endif %} decoding="async">
                                    </a>
                                    {% if image.caption %}<figcaption>{{ image.caption }}</figcaption>{% endif %}
                                </figure>
                            </li>
                        {% endfor %}
                    </ul>
                {% else %}
                    <div class="shop-gallery__empty">
                        <svg viewBox="0 0 100 130" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
                            <path d="m25 63 25 57 25-57H25Zm8 18 32 22M42 64l28 20M64 64 39 96M74 69l-29 41" />
                            <path d="M25 63c-15 0-16-23-2-28-2-19 22-31 36-18 19-2 29 14 23 27 10 11 4 20-7 19" />
                        </svg>
                        <p>Aucune photo pour le moment.</p>
                    </div>
                {% endif %}
            </section>

            <div class="shop-info">
                <section class="shop-about" aria-labelledby="shop-about-title">
                    <h2 id="shop-about-title">À propos</h2>
                    {% if shop.description %}
                        <p class="shop-description">{{ shop.description }}</p>
                    {% else %}
                        <p class="shop-description">Cette crèmerie n’a pas encore ajouté de description.</p>
                    {% endif %}
                </section>

                {% if categories %}
                    <section class="shop-specialties" aria-labelledby="shop-specialties-title">
                        <h3 id="shop-specialties-title">Les spécialités</h3>
                        <ul class="shop-tags">
                            {% for category in categories %}<li>{{ category.name }}</li>{% endfor %}
                        </ul>
                    </section>
                {% endif %}

                <section class="shop-address" aria-labelledby="shop-address-title">
                    <div class="shop-address__icon" aria-hidden="true">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M20 10c0 6-8 12-8 12S4 16 4 10a8 8 0 1 1 16 0Z" /><circle cx="12" cy="10" r="2.5" /></svg>
                    </div>
                    <div>
                        <h3 id="shop-address-title">Adresse</h3>
                        <address>
                            {{ shop.address }}<br>
                            {{ shop.city_name }}, {{ shop.province_name }}
                        </address>
                        <a class="shop-map" href="https://www.google.com/maps/search/?api=1&amp;query={{ (shop.address ~ ', ' ~ shop.city_name ~ ', ' ~ shop.province_name)|url_encode }}" target="_blank" rel="noopener noreferrer">Voir sur la carte<span class="shop-sr-only"> (nouvel onglet)</span></a>
                    </div>
                </section>
                {% if guest %}
                    <div class="shop-save">
                        <a class="shop-button" href="{{ base }}/login">Se connecter pour ajouter aux favoris</a>
                    </div>
                {% else %}
                    <form class="shop-save favorite-form" method="post" action="{{ base }}/shops/{{ shop.id }}/favorite{% if is_favorite %}/delete{% endif %}">
                        <button class="shop-button" type="submit" aria-pressed="{{ is_favorite ? 'true' : 'false' }}">{% if is_favorite %}Retirer des favoris{% else %}Ajouter aux favoris{% endif %}</button>
                        <p class="favorite-message" role="status"></p>
                    </form>
                    <script type="module" src="{{ asset }}/js/favorite-toggle.js"></script>
                {% endif %}
            </div>
        </div>
    </article>

    <section class="shop-reviews" id="avis" aria-labelledby="shop-reviews-title">
        <header class="shop-reviews__heading">
            <div>
                <h2 id="shop-reviews-title">Avis</h2>
            </div>
            <span class="shop-review-count">{{ reviews|length }} avis</span>
        </header>

        <div class="shop-reviews__layout">
            <div class="shop-review-summary">
                {% if reviews %}
                    <p class="shop-review-summary__score">{{ shop.average_rating|number_format(1, ',') }}<span>/5</span></p>
                    <p>Basée sur {{ reviews|length }} avis de la communauté.</p>
                {% else %}
                    <h3>Vous connaissez cette crèmerie?</h3>
                    <p>Donnez votre avis.</p>
                {% endif %}

                {# Formulaire d'avis #}
                {% if guest %}
                    <a class="shop-button shop-button--light" href="{{ base }}/login">Se connecter pour donner son avis</a>
                {% elseif reviews|filter(review => review.user_id == session.user_id)|length > 0 %}
                    <p class="review-done">Vous avez déjà donné votre avis. Merci!</p>
                {% else %}
                    <form class="review-form form-card" method="post" action="{{ base }}/shops/{{ shop.id }}/reviews" novalidate data-validate>
                        <div class="form-field">
                            <label for="rating">Note</label>
                            <select id="rating" name="rating" required>
                                <option value="">Choisir une note</option>
                                {% for note in 5..1 %}
                                    <option value="{{ note }}">{{ note }} / 5</option>
                                {% endfor %}
                            </select>
                        </div>

                        <div class="form-field">
                            <label for="comment">Commentaire</label>
                            <textarea id="comment" name="comment" rows="4" maxlength="2000" required></textarea>
                        </div>

                        <button class="shop-button shop-button--light" type="submit">Publier mon avis</button>
                        <p class="review-message" role="status"></p>
                    </form>
                    <script type="module" src="{{ asset }}/js/form-validation.js"></script>
                    <script type="module" src="{{ asset }}/js/reviews.js"></script>
                {% endif %}
            </div>

            {% if reviews %}
                <ol class="shop-review-list">
                    {% for review in reviews %}
                        <li>
                            <article class="shop-review-card">
                                <header>
                                    <span class="shop-review-avatar" aria-hidden="true">{{ review.first_name|first }}</span>
                                    <div class="shop-review-author">
                                        <p>{{ review.first_name }} {{ review.last_name|first }}.</p>
                                        <time datetime="{{ review.created_at|date('Y-m-d') }}">{{ review.created_at|date('d/m/Y') }}</time>
                                    </div>
                                    <p class="shop-review-score"><span aria-hidden="true">★</span> {{ review.rating }}/5</p>
                                </header>
                                {% if review.comment %}<p class="shop-review-text">{{ review.comment }}</p>{% endif %}
                            </article>
                        </li>
                    {% endfor %}
                </ol>
            {% else %}
                <div class="shop-reviews__empty">
                    <p>Aucun avis pour le moment.</p>
                </div>
            {% endif %}
        </div>
    </section>
</div>

{{ include('layouts/footer.php') }}