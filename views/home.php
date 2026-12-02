{{ include('layouts/header.php', {title: 'Accueil'}) }}

    <h1>Trouvez votre crèmerie.</h1>

    <ul>
        {% for shop in shops %}
            <li>{{ shop.name }}</li>
        {% endfor %}
    </ul>

{{ include('layouts/footer.php') }}