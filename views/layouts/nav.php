<nav>
    <a href="{{ base }}/" class="logo">
        <img src="{{ asset }}/img/Cone-Logo-White.svg" alt="Logo officiel Cône Fraise" width="150">
    </a>

    <input type="checkbox" id="nav-toggle" class="nav-toggle">
    <label for="nav-toggle" class="nav-toggle-label" aria-label="Menu">
        <span></span>
        <span></span>
        <span></span>
    </label>

    <ul id="nav-menu">
        {% if guest is defined and not guest %}
            <li><a href="{{ base }}/shops/favorites">Mes favoris</a></li>
            <li><a href="{{ base }}/orders">Mes commandes</a></li>
            <li><a href="{{ base }}/account">Mon compte</a></li>
            {% if session.user_role == 'admin' %}
                <li><a href="{{ base }}/shops/owned">Mes crèmeries</a></li>
                <li><a href="{{ base }}/shops/create" class="nav-cta">Ajouter une crèmerie</a></li>
            {% endif %}
            <li>
                <form method="post" action="{{ base }}/logout">
                    <button type="submit">Se déconnecter</button>
                </form>
            </li>
        {% else %}
            <li><a href="{{ base }}/login">Se connecter</a></li>
            <li><a href="{{ base }}/register" class="nav-cta">Créer un compte</a></li>
        {% endif %}
        <li>
            <button
                id="dark-mode-toggle"
                class="dark-mode-toggle"
                type="button"
                aria-label="Activer le thème sombre"
                aria-pressed="false"
                hidden
            >
                <svg viewBox="0 0 496 496" xmlns="http://www.w3.org/2000/svg" aria-hidden="true" focusable="false">
                    <path fill="currentColor" d="M8,256C8,393,119,504,256,504S504,393,504,256,393,8,256,8,8,119,8,256ZM256,440V72a184,184,0,0,1,0,368Z" transform="translate(-8 -8)"/>
                </svg>
            </button>
        </li>
    </ul>
</nav>