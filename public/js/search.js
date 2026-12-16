const form = document.querySelector("form[role='search']");
const results = document.querySelector("#results");
const province = document.querySelector("#province");
const city = document.querySelector("#city");
const sortError = document.querySelector("#sort-error");

// Position du visiteur, demandée une seule fois
let position = null;

// Toutes les villes, gardées en mémoire
const allCities = city !== null ? [...city.options].slice(1) : [];

if (form !== null && results !== null) {
    // Province choisie : on garde juste ses villes
    province.addEventListener("change", filterCities);
    filterCities();

    form.addEventListener("submit", (event) => {
        event.preventDefault();
        updateShops(true);
    });

    form.addEventListener("change", () => {
        updateShops(true);
    });

    // Précédent / Suivant
    window.addEventListener("popstate", () => {
        const params = new URLSearchParams(location.search);
        fillForm(params);
        updateShops(false);
    });
}

// Charge les crèmeries filtrées
async function updateShops(addToHistory) {
    const params = new URLSearchParams(new FormData(form));
    sortError.hidden = true;

    // Tri par proximité
    if (params.get("sort") === "proximity") {
        try {
            const coords = await getPosition();
            params.set("latitude", coords.latitude);
            params.set("longitude", coords.longitude);
        } catch (error) {
            // Refusé, on revient au tri par nom
            sortError.textContent = "Impossible d’obtenir votre position. Les crèmeries sont triées par nom.";
            sortError.hidden = false;
            form.querySelector("#sort").value = "name";
            params.set("sort", "name");
        }
    }

    try {
        const response = await fetch(`/api/stores?${params}`);
        if (!response.ok) {
            throw new Error(`Erreur ${response.status}`);
        }
        const data = await response.json();
        showShops(data.shops);

        if (addToHistory) {
            history.pushState(null, "", `?${params}`);
        }
    } catch (error) {
        results.innerHTML = `<div class="shop-empty"><h2>Oups!</h2><p>Impossible de charger les crèmeries pour le moment. Réessayez dans quelques instants.</p></div>`;
    }
}

// Demande la position au navigateur
function getPosition() {
    return new Promise((resolve, reject) => {
        if (position !== null) {
            resolve(position);
            return;
        }
        if (!("geolocation" in navigator)) {
            reject(new Error("Géolocalisation non disponible"));
            return;
        }
        navigator.geolocation.getCurrentPosition(
            (result) => {
                position = result.coords;
                resolve(position);
            },
            (error) => reject(error),
            { timeout: 10000 }
        );
    });
}

// Remet les filtres de l'URL dans le formulaire
function fillForm(params) {
    form.querySelector("#search").value = params.get("search") ?? "";
    province.value = params.get("province_id") ?? "";
    filterCities();
    city.value = params.get("city_id") ?? "";
    form.querySelector("#sort").value = params.get("sort") ?? "name";

    const checkedCategories = params.getAll("categories[]");
    for (const checkbox of form.querySelectorAll("input[name='categories[]']")) {
        checkbox.checked = checkedCategories.includes(checkbox.value);
    }
}

// Montre seulement les villes de la province choisie
function filterCities() {
    const selected = city.value;
    const cities = allCities.filter((option) => province.value === "" || option.dataset.province === province.value);
    city.replaceChildren(city.options[0], ...cities);
    city.value = selected;

    // La ville choisie n'est pas dans cette province
    if (city.selectedIndex === -1) {
        city.value = "";
    }
}

// Affiche les crèmeries
function showShops(shops) {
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

// Carte d'une crèmerie
function shopToHTML(shop) {
    const name = escapeHTML(shop.name);
    let html = `<li><article class="shop-card">`;

    if (shop.image_url) {
        const caption = escapeHTML(shop.image_caption ?? "");
        html += `<figure class="shop-card__image">`;
        html += `<a href="/shops/${shop.id}" aria-label="Découvrir ${name}" tabindex="-1">`;
        html += `<img src="${escapeHTML(shop.image_url)}" alt="${caption}" loading="lazy" decoding="async">`;
        html += `</a>`;
        html += `<figcaption>${caption}</figcaption>`;
        html += `</figure>`;
    }

    html += `<div class="shop-card__body"><div class="shop-card__heading">`;
    html += `<h2><a href="/shops/${shop.id}">${name}</a></h2>`;

    if (shop.average_rating) {
        const rating = Number(shop.average_rating).toFixed(1).replace(".", ",");
        html += `<p class="shop-card__rating">`;
        html += `<svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="m12 2.5 2.94 5.96 6.58.96-4.76 4.64 1.12 6.55L12 17.52l-5.88 3.09 1.12-6.55L2.48 9.42l6.58-.96L12 2.5Z"/></svg>`;
        html += `<span class="shop-card__sr-only">Note moyenne :</span>`;
        html += `<span>${rating}</span>`;
        html += `<span class="shop-card__rating-max">/ 5</span>`;
        html += `</p>`;
    }
    html += `</div>`;

    html += `<div class="shop-card__address"><address>`;
    html += `${escapeHTML(shop.address)}<br>${escapeHTML(shop.city_name)}, ${escapeHTML(shop.province_name)}`;
    html += `</address>`;

    // Distance (tri par proximité)
    if (shop.distance !== undefined) {
        const distance = Number(shop.distance).toFixed(1).replace(".", ",");
        html += `<p>À ${distance} km</p>`;
    }
    html += `</div>`;

    if (shop.description) {
        html += `<p class="shop-card__description">${escapeHTML(shop.description)}</p>`;
    }

    if (shop.categories) {
        html += `<ul class="shop-card__categories" aria-label="Catégories">`;
        for (const category of shop.categories.split(", ")) {
            html += `<li>${escapeHTML(category)}</li>`;
        }
        html += `</ul>`;
    }

    html += `</div></article></li>`;
    return html;
}

// Protection XSS
function escapeHTML(text) {
    return String(text)
        .replaceAll("&", "&amp;")
        .replaceAll("<", "&lt;")
        .replaceAll(">", "&gt;")
        .replaceAll('"', "&quot;")
        .replaceAll("'", "&#39;");
}