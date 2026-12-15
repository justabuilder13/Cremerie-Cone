{{ include('layouts/header.php', {title: 'Modifier ' ~ shop.name, scripts: ['cities.js', 'form-validation.js']}) }}

<h1>Modifier {{ shop.name }}</h1>

<form class="shop-form form-card" method="post" action="{{ base }}/shops/{{ shop.id }}/edit" enctype="multipart/form-data" novalidate data-validate>
    {{ include('shop/form.php') }}

    <div class="form-actions">
        <button class="button" type="submit">Enregistrer les modifications</button>
        <a href="{{ base }}/shops/{{ shop.id }}">Annuler</a>
    </div>
</form>

<section class="shop-delete" aria-labelledby="shop-delete-title">
    <h2 id="shop-delete-title">Supprimer la crèmerie</h2>
    <p>Cette action supprimera définitivement la crèmerie, ses images et ses avis.</p>

    <form method="post" action="{{ base }}/shops/{{ shop.id }}/delete">
        <button class="button button--danger" type="submit">Supprimer la crèmerie</button>
    </form>
</section>

{{ include('layouts/footer.php') }}