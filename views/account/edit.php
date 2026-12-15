{{ include('layouts/header.php', {title: 'Modifier mon profil', scripts: ['cities.js', 'form-validation.js']}) }}

<section class="auth-page" aria-labelledby="account-title">
    <h1 id="account-title">Modifier mon profil</h1>
    <p class="auth-lead">Seuls le prénom, le nom et le courriel sont obligatoires.</p>

    <form class="form-card" method="post" action="{{ base }}/account/edit" novalidate data-validate>
        <div class="form-field">
            <label for="first_name">Prénom</label>
            <input type="text" id="first_name" name="first_name" value="{{ user.first_name ?? '' }}" maxlength="100" autocomplete="given-name" {% if errors.first_name is defined %}aria-invalid="true" aria-describedby="first_name-error"{% endif %} required>
            {% if errors.first_name is defined %}
                <p class="form-error" id="first_name-error">{{ errors.first_name }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="last_name">Nom</label>
            <input type="text" id="last_name" name="last_name" value="{{ user.last_name ?? '' }}" maxlength="100" autocomplete="family-name" {% if errors.last_name is defined %}aria-invalid="true" aria-describedby="last_name-error"{% endif %} required>
            {% if errors.last_name is defined %}
                <p class="form-error" id="last_name-error">{{ errors.last_name }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="email">Courriel</label>
            <input type="email" id="email" name="email" value="{{ user.email ?? '' }}" maxlength="254" autocomplete="email" {% if errors.email is defined %}aria-invalid="true" aria-describedby="email-error"{% endif %} required>
            {% if errors.email is defined %}
                <p class="form-error" id="email-error">{{ errors.email }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="phone">Téléphone</label>
            <input type="tel" id="phone" name="phone" value="{{ user.phone ?? '' }}" maxlength="30" autocomplete="tel" placeholder="514-555-0101" {% if errors.phone is defined %}aria-invalid="true" aria-describedby="phone-error"{% endif %}>
            {% if errors.phone is defined %}
                <p class="form-error" id="phone-error">{{ errors.phone }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="birth_date">Date de naissance</label>
            <input type="date" id="birth_date" name="birth_date" value="{{ user.birth_date ?? '' }}" max="{{ 'now'|date('Y-m-d') }}" autocomplete="bday" {% if errors.birth_date is defined %}aria-invalid="true" aria-describedby="birth_date-error"{% endif %}>
            {% if errors.birth_date is defined %}
                <p class="form-error" id="birth_date-error">{{ errors.birth_date }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="address">Adresse</label>
            <input type="text" id="address" name="address" value="{{ user.address ?? '' }}" maxlength="255" autocomplete="street-address" {% if errors.address is defined %}aria-invalid="true" aria-describedby="address-error"{% endif %}>
            {% if errors.address is defined %}
                <p class="form-error" id="address-error">{{ errors.address }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="province">Province</label>
            <select id="province" name="province_id">
                <option value="">Choisir une province</option>
                {% for province in provinces %}
                    <option value="{{ province.id }}" {% if province.id == (user.province_id ?? '') %}selected{% endif %}>{{ province.name }}</option>
                {% endfor %}
            </select>
        </div>

        <div class="form-field">
            <label for="city">Ville</label>
            {# Villes groupées par province (cities.js garde seulement celles de la province) #}
            <select id="city" name="city_id" {% if errors.city_id is defined %}aria-invalid="true" aria-describedby="city-error"{% endif %}>
                <option value="">Choisir une ville</option>
                {% for province in provinces %}
                    <optgroup label="{{ province.name }}">
                        {% for city in cities|filter(city => city.province_id == province.id) %}
                            <option value="{{ city.id }}" {% if city.id == (user.city_id ?? '') %}selected{% endif %}>{{ city.name }}</option>
                        {% endfor %}
                    </optgroup>
                {% endfor %}
            </select>
            {% if errors.city_id is defined %}
                <p class="form-error" id="city-error">{{ errors.city_id }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="postal_code">Code postal</label>
            <input type="text" id="postal_code" name="postal_code" value="{{ user.postal_code ?? '' }}" maxlength="7" autocomplete="postal-code" placeholder="H2J 2K8" {% if errors.postal_code is defined %}aria-invalid="true" aria-describedby="postal_code-error"{% endif %}>
            {% if errors.postal_code is defined %}
                <p class="form-error" id="postal_code-error">{{ errors.postal_code }}</p>
            {% endif %}
        </div>

        <div class="form-actions">
            <button class="button" type="submit">Enregistrer</button>
            <a href="{{ base }}/account">Annuler</a>
        </div>
    </form>
</section>

{{ include('layouts/footer.php') }}