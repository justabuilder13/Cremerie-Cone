{{ include('layouts/header.php', {title: 'Accueil', scripts: ['search.js']}) }}

    <h1>Trouvez votre crèmerie.</h1>

    <form class="shop-search" method="get" action="{{ base }}/" role="search">
        <div class="form-field shop-search__query">
            <label for="search">Rechercher</label>
            <input type="search" id="search" name="search" value="{{ filters.search ?? '' }}" placeholder="Nom d’une crèmerie" autocomplete="off" enterkeyhint="search">
        </div>

        <div class="form-field">
            <label for="province">Province</label>
            <select id="province" name="province_id">
                <option value="">Toutes les provinces</option>
                {% for province in provinces %}
                    <option value="{{ province.id }}" {% if province.id == (filters.province_id ?? '') %}selected{% endif %}>{{ province.name }}</option>
                {% endfor %}
            </select>
        </div>

        <div class="form-field">
            <label for="city">Ville</label>
            <select id="city" name="city_id">
                <option value="">Toutes les villes</option>
                {% for city in cities %}
                    <option value="{{ city.id }}" data-province="{{ city.province_id }}" {% if city.id == (filters.city_id ?? '') %}selected{% endif %}>{{ city.name }}</option>
                {% endfor %}
            </select>
        </div>

        <button class="button shop-search__submit" type="submit">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true">
                <circle cx="10.5" cy="10.5" r="6.5"></circle>
                <path d="m16 16 4.5 4.5"></path>
            </svg>
            Rechercher
        </button>

        <fieldset class="form-choices shop-search__categories">
            <legend>Catégories</legend>
            {% for category in categories %}
                <div class="choice">
                    <input type="checkbox" id="category-{{ category.id }}" name="categories[]" value="{{ category.id }}" {% if category.id in (filters.categories ?? []) %}checked{% endif %}>
                    <label for="category-{{ category.id }}">
                        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                            <path class="filter-plus" d="M8 3v10M3 8h10"></path>
                            <path class="filter-check" d="m3 8 3 3 7-7"></path>
                        </svg>
                        {{ category.name }}
                    </label>
                </div>
            {% endfor %}
        </fieldset>

        <div class="shop-search__footer">
            <div class="shop-search__sort">
                <label for="sort">Trier par</label>
                <select id="sort" name="sort">
                    <option value="name" {% if (filters.sort ?? 'name') == 'name' %}selected{% endif %}>Nom : A à Z</option>
                    <option value="rating" {% if (filters.sort ?? '') == 'rating' %}selected{% endif %}>Mieux notées</option>
                    <option value="newest" {% if (filters.sort ?? '') == 'newest' %}selected{% endif %}>Plus récentes</option>
                    <option value="proximity" {% if (filters.sort ?? '') == 'proximity' %}selected{% endif %}>Plus proches</option>
                </select>
                <p id="sort-error" class="form-error" role="alert" hidden></p>
            </div>
            <a class="shop-search__reset" href="{{ base }}/">Effacer les filtres</a>
        </div>
    </form>

    <div id="results" aria-live="polite">
        {{ include('shop/list.php') }}
    </div>

{{ include('layouts/footer.php') }}