{{ include('layouts/header.php', {title: 'Se connecter', scripts: ['password-toggle.js']}) }}

<section class="auth-page" aria-labelledby="auth-title">
    <h1 id="auth-title">Se connecter</h1>
    <p class="auth-lead">Retrouvez vos favoris, vos avis et vos crèmeries.</p>

    <form class="form-card" method="post" action="{{ base }}/login">
        {% if errors.message is defined %}
            <ul class="form-errors" role="alert">
                <li>{{ errors.message }}</li>
            </ul>
        {% endif %}

        <div class="form-field">
            <label for="email">Courriel</label>
            <input type="email" id="email" name="email" value="{{ user.email ?? '' }}" autocomplete="email" {% if errors.email is defined %}aria-invalid="true" aria-describedby="email-error"{% endif %} required>
            {% if errors.email is defined %}
                <p class="form-error" id="email-error">{{ errors.email }}</p>
            {% endif %}
        </div>

        <div class="form-field">
            <label for="password">Mot de passe</label>
            <password-toggle>
                <input type="password" id="password" name="password" autocomplete="current-password" {% if errors.password is defined %}aria-invalid="true" aria-describedby="password-error"{% endif %} required>
            </password-toggle>
            {% if errors.password is defined %}
                <p class="form-error" id="password-error">{{ errors.password }}</p>
            {% endif %}
        </div>

        <div class="form-actions">
            <button class="button" type="submit">Se connecter</button>
            <p>
                Pas encore de compte?
                <a href="{{ base }}/register">Créer un compte</a>
            </p>
        </div>
    </form>
</section>

{{ include('layouts/footer.php') }}