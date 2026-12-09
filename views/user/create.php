{{ include('layouts/header.php', {title: 'Créer un compte', scripts: ['password-toggle.js', 'password-validation.js']}) }}

<section class="auth-page" aria-labelledby="auth-title">
    <h1 id="auth-title">Créer un compte</h1>
    <p class="auth-lead">Gardez vos favoris et partagez vos avis.</p>

    <form class="form-card" method="post" action="{{ base }}/register">
        <div class="form-field">
            <label for="first_name">Prénom</label>
            <input type="text" id="first_name" name="first_name" value="{{ user.first_name ?? '' }}" autocomplete="given-name" {% if errors.first_name is defined %}aria-invalid="true" aria-describedby="first_name-error"{% endif %} required>
            {% if errors.first_name is defined %}
                <p class="form-error" id="first_name-error">{{ errors.first_name }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="last_name">Nom</label>
            <input type="text" id="last_name" name="last_name" value="{{ user.last_name ?? '' }}" autocomplete="family-name" {% if errors.last_name is defined %}aria-invalid="true" aria-describedby="last_name-error"{% endif %} required>
            {% if errors.last_name is defined %}
                <p class="form-error" id="last_name-error">{{ errors.last_name }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="email">Courriel</label>
            <input type="email" id="email" name="email" value="{{ user.email ?? '' }}" autocomplete="email" {% if errors.email is defined %}aria-invalid="true" aria-describedby="email-error"{% endif %} required>
            {% if errors.email is defined %}
                <p class="form-error" id="email-error">{{ errors.email }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="password">Mot de passe</label>
            <p class="form-hint" id="password-hint">Au moins 8 caractères, une lettre majuscule et un chiffre.</p>
            <ul class="password-criteria" id="password-criteria" aria-live="polite">
                <li data-rule="length">8 caractères ou plus</li>
                <li data-rule="uppercase">Une lettre majuscule</li>
                <li data-rule="digit">Un chiffre</li>
            </ul>
            <password-toggle>
                <input type="password" id="password" name="password" autocomplete="new-password" aria-describedby="password-hint{% if errors.password is defined %} password-error{% endif %}" {% if errors.password is defined %}aria-invalid="true"{% endif %} required>
            </password-toggle>
            {% if errors.password is defined %}
                <p class="form-error" id="password-error">{{ errors.password }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="password_confirmation">Confirmer le mot de passe</label>
            <password-toggle>
                <input type="password" id="password_confirmation" name="password_confirmation" autocomplete="new-password" {% if errors.password_confirmation is defined %}aria-invalid="true" aria-describedby="password_confirmation-error"{% endif %} required>
            </password-toggle>
            {% if errors.password_confirmation is defined %}
                <p class="form-error" id="password_confirmation-error">{{ errors.password_confirmation }}</p>
            {% endif %}
        </div>

        <div class="form-actions">
            <button class="button" type="submit">Créer le compte</button>
            <p>
                Vous avez déjà un compte?
                <a href="{{ base }}/login">Se connecter</a>
            </p>
        </div>
    </form>
</section>

{{ include('layouts/footer.php') }}