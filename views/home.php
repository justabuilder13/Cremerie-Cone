{{ include('layouts/header.php', {title: 'Accueil'}) }}

    <h1>Trouvez votre crèmerie.</h1>

    <div id="results">
        {{ include('shop/list.php') }}
    </div>

{{ include('layouts/footer.php') }}