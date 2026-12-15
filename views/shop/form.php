{# Champs du formulaire (ajout et modification) #}

<div class="shop-form-layout">
    <div class="shop-form-layout__left">
        <div class="form-field">
            <label for="name">Nom</label>
            <input type="text" id="name" name="name" value="{{ shop.name ?? '' }}" maxlength="150" {% if errors.name is defined %}aria-invalid="true" aria-describedby="name-error"{% endif %} required>
            {% if errors.name is defined %}
                <p class="form-error" id="name-error">{{ errors.name }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="address">Adresse</label>
            <input type="text" id="address" name="address" value="{{ shop.address ?? '' }}" maxlength="255" autocomplete="street-address" {% if errors.address is defined %}aria-invalid="true" aria-describedby="address-error"{% endif %} required>
            {% if errors.address is defined %}
                <p class="form-error" id="address-error">{{ errors.address }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="province">Province</label>
            <select id="province" name="province_id" {% if errors.province_id is defined %}aria-invalid="true" aria-describedby="province-error"{% endif %} required>
                <option value="">Choisir une province</option>
                {% for province in provinces %}
                    <option value="{{ province.id }}" {% if province.id == (shop.province_id ?? '') %}selected{% endif %}>{{ province.name }}</option>
                {% endfor %}
            </select>
            {% if errors.province_id is defined %}
                <p class="form-error" id="province-error">{{ errors.province_id }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="city">Ville</label>
            {# Villes groupées par province #}
            <select id="city" name="city_id" {% if errors.city_id is defined %}aria-invalid="true" aria-describedby="city-error"{% endif %} required>
                <option value="">Choisir une ville</option>
                {% for province in provinces %}
                    <optgroup label="{{ province.name }}">
                        {% for city in cities|filter(city => city.province_id == province.id) %}
                            <option value="{{ city.id }}" {% if city.id == (shop.city_id ?? '') %}selected{% endif %}>{{ city.name }}</option>
                        {% endfor %}
                    </optgroup>
                {% endfor %}
            </select>
            {% if errors.city_id is defined %}
                <p class="form-error" id="city-error">{{ errors.city_id }}</p>
            {% endif %}
        </div>
    </div>

    <div class="shop-form-layout__right">
        <div class="form-field shop-form__field--description">
            <label for="description">Description</label>
            <textarea id="description" name="description" rows="8" maxlength="2000" {% if errors.description is defined %}aria-invalid="true" aria-describedby="description-error"{% endif %} required>{{ shop.description ?? '' }}</textarea>
            {% if errors.description is defined %}
                <p class="form-error" id="description-error">{{ errors.description }}</p>
            {% endif %}
        </div>
    </div>
</div>

<fieldset class="shop-images">
    <legend>Images</legend>

    {% for number in 1..3 %}
        {% set file = 'image' ~ number %}
        {% set url = 'image' ~ number ~ '_url' %}
        {% set caption = 'image' ~ number ~ '_caption' %}
        {% set saved = shop[url] ?? '' %}
        <div class="shop-image">
            <h2>Image {{ number }} {% if number == 1 %}(obligatoire){% else %}(facultative){% endif %}</h2>

            {# Image déjà enregistrée #}
            {% if saved %}
                <input type="hidden" name="{{ file }}_keep" value="1">
            {% endif %}

            <label for="{{ file }}">Fichier (JPG, PNG ou WebP, 2 Mo maximum)</label>
            <input type="file" id="{{ file }}" name="{{ file }}" accept="image/jpeg,image/png,image/webp" {% if errors[file] is defined %}aria-invalid="true" aria-describedby="{{ file }}-error"{% endif %} {% if number == 1 and not saved %}required{% endif %}>
            {% if errors[file] is defined %}
                <p class="form-error" id="{{ file }}-error">{{ errors[file] }}</p>
            {% endif %}

            {# Aperçu et erreur #}
            <img class="image-preview" data-preview-for="{{ file }}" {% if saved %}src="{{ saved }}"{% else %}hidden{% endif %} alt="Aperçu de l’image {{ number }}">
            <p class="form-error" id="{{ file }}-load-error" aria-live="polite" hidden></p>

            <label for="{{ caption }}">Légende</label>
            <input type="text" id="{{ caption }}" name="{{ caption }}" value="{{ shop[caption] ?? '' }}" maxlength="255" {% if number > 1 %}data-required-if="{{ file }}"{% endif %} {% if errors[caption] is defined %}aria-invalid="true" aria-describedby="{{ caption }}-error"{% endif %} {% if number == 1 %}required{% endif %}>
            {% if errors[caption] is defined %}
                <p class="form-error" id="{{ caption }}-error">{{ errors[caption] }}</p>
            {% endif %}
        </div>
    {% endfor %}

    {# Cachés sans JS #}
    <button type="button" id="add-image" class="button button--secondary" hidden>Ajouter une image</button>
    <button type="button" id="remove-image" class="button button--danger" hidden>Retirer une image</button>
</fieldset>

<fieldset class="form-choices" data-required="categories" data-message="Choisissez au moins une catégorie." {% if errors.categories is defined %}aria-describedby="categories-error"{% endif %}>
    <legend>Catégories (au moins une)</legend>
    {% for category in categories %}
        <div class="choice">
            <input type="checkbox" id="category-{{ category.id }}" name="categories[]" value="{{ category.id }}" {% if category.id in (shop.categories ?? []) %}checked{% endif %}>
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
{% if errors.categories is defined %}
    <p class="form-error" id="categories-error">{{ errors.categories }}</p>
{% endif %}

<script type="module" src="{{ asset }}/js/image-preview.js"></script>
<script type="module" src="{{ asset }}/js/repeatable-fields.js"></script>