{{ include('layouts/header.php', {title: 'Mon compte'}) }}

<section class="auth-page" aria-labelledby="account-title">
    <h1 id="account-title">Mon compte</h1>
    <p class="auth-lead">Vos informations personnelles.</p>

    <div class="form-card">
        <dl class="account-details">
            <dt>Nom</dt>
            <dd>{{ user.first_name }} {{ user.last_name }}</dd>

            <dt>Courriel</dt>
            <dd>{{ user.email }}</dd>

            <dt>Téléphone</dt>
            <dd>{{ user.phone|default('Non indiqué') }}</dd>

            <dt>Adresse</dt>
            <dd>
                {% if user.address or user.city_name %}
                    {{ user.address }}<br>
                    {{ user.city_name }}{% if user.province_name %}, {{ user.province_name }}{% endif %}
                    {{ user.postal_code }}
                {% else %}
                    Non indiquée
                {% endif %}
            </dd>

            <dt>Date de naissance</dt>
            <dd>{{ user.birth_date ? user.birth_date|date('d/m/Y') : 'Non indiquée' }}</dd>
        </dl>

        <div class="form-actions">
            <a class="button" href="{{ base }}/account/edit">Modifier mon profil</a>
        </div>
    </div>
</section>

{{ include('layouts/footer.php') }}