{{ include('layouts/header.php', {title: 'Mes favoris'}) }}

<h1>Mes favoris</h1>

{# favorites : affiche le bouton Retirer #}
{{ include('shop/list.php', {favorites: true}) }}

<script type="module" src="{{ asset }}/js/favorite-toggle.js"></script>

{{ include('layouts/footer.php') }}