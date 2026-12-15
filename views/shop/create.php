{{ include('layouts/header.php', {title: 'Ajouter une crèmerie', scripts: ['cities.js', 'form-validation.js']}) }}

<h1>Ajouter une crèmerie</h1>

<form class="shop-form form-card" method="post" action="{{ base }}/shops/create" enctype="multipart/form-data" novalidate data-validate>
    {{ include('shop/form.php') }}

    <div class="form-actions">
        <button class="button" type="submit">Ajouter la crèmerie</button>
        <a href="{{ base }}/shops/owned">Annuler</a>
    </div>
</form>

{{ include('layouts/footer.php') }}