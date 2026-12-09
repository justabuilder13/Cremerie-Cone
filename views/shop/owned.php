{{ include('layouts/header.php', {title: 'Mes crèmeries'}) }}

<div class="owned-heading">
    <h1>Mes crèmeries</h1>
    <a class="button" href="{{ base }}/shops/create">Ajouter une crèmerie</a>
</div>

{# manage : affiche le bouton Modifier #}
{{ include('shop/list.php', {manage: true}) }}

{{ include('layouts/footer.php') }}