const form = document.querySelector("form[role='search']");

liveSearch();

/**
 * Écoute le formulaire pour filtrer et trier sans recharger
 *
 * @returns {void}
 */
function liveSearch() {
    if (form === null) {
        return;
    }

    const sort = form.querySelector("#sort");

    form.addEventListener("submit", (event) => {
        if (sort && sort.value === "proximity") {
            return;
        }
        event.preventDefault();
        updateShops();
    });

    form.addEventListener("change", () => {
        if (sort && sort.value === "proximity") {
            return;
        }
        updateShops();
    });
}

/**
 * Va chercher les crèmeries filtrées et met à jour la page et l'URL
 *
 * @returns {Promise<void>}
 */
async function updateShops() {
    const params = new URLSearchParams(new FormData(form));

    try {
        const response = await fetch(`/api/shops?${params}`);
        if (!response.ok) {
            return;
        }
        const data = await response.json();
        showShops(data.shops);
        history.replaceState(null, "", `?${params}`);
    } catch (error) {
        console.error(error.message);
    }
}

/**
 * Affiche les crèmeries reçues
 *
 * @param {Array<object>} shops
 * @returns {void}
 */
function showShops(shops) {
    const results = document.querySelector("#results");
    if (results === null) {
        return;
    }

    if (shops.length === 0) {
        results.innerHTML = `<div class="shop-empty"><h2>Aucune crèmerie trouvée</h2><p>Essayez une autre ville ou retirez quelques filtres.</p><a href="/">Voir toutes les crèmeries</a></div>`;
        return;
    }

    const noun = shops.length === 1 ? "crèmerie trouvée" : "crèmeries trouvées";
    let html = `<p class="shop-count">${shops.length} ${noun}</p><ol class="shop-list">`;
    for (const shop of shops) {
        html += shopToHTML(shop);
    }
    html += "</ol>";
    results.innerHTML = html;
}

/**
 * Construit le HTML d'une crèmerie
 *
 * @param {object} shop
 * @returns {string}
 */
function shopToHTML(shop) {
    let html = `<li><article class="shop-card">`;

    if (shop.image) {
        html += `<figure class="shop-card__image">`;
        html += `<a href="/shops/${shop.id}" aria-label="Découvrir ${shop.name}" tabindex="-1">`;
        html += `<img src="${shop.image.url}" alt="${shop.image.caption}" loading="lazy" decoding="async">`;
        html += `</a>`;
        html += `<figcaption>${shop.image.caption}</figcaption>`;
        html += `</figure>`;
    }

    html += `<div class="shop-card__body">`;
    html += `<div class="shop-card__heading">`;
    html += `<h2><a href="/shops/${shop.id}">${shop.name}</a></h2>`;

    if (shop.average_rating) {
        html += `<p class="shop-card__rating">`;
        html += `<svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="m12 2.5 2.94 5.96 6.58.96-4.76 4.64 1.12 6.55L12 17.52l-5.88 3.09 1.12-6.55L2.48 9.42l6.58-.96L12 2.5Z"/></svg>`;
        html += `<span class="shop-card__sr-only">Note moyenne :</span>`;
        html += `<span>${shop.average_rating.toFixed(1)}</span>`;
        html += `<span class="shop-card__rating-max">/ 5</span>`;
        html += `</p>`;
    }

    html += `</div>`;

    html += `<div class="shop-card__address"><p>${shop.address.street}, ${shop.address.city}, ${shop.address.province}</p></div>`;

    if (shop.description) {
        html += `<p class="shop-card__description">${shop.description}</p>`;
    }

    if (shop.categories.length > 0) {
        html += `<ul class="shop-card__categories" aria-label="Catégories">`;
        for (const category of shop.categories) {
            html += `<li>${category}</li>`;
        }
        html += `</ul>`;
    }

    html += `</div>`;
    html += `</article></li>`;
    return html;
}