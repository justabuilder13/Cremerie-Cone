// Publier un avis sans recharger la page
const form = document.querySelector(".review-form");

if (form) {
  form.addEventListener("submit", async (event) => {
    // form-validation.js a déjà bloqué l'envoi s'il y a des erreurs
    if (event.defaultPrevented) {
      return;
    }
    event.preventDefault();

    const button = form.querySelector("button");
    const message = form.querySelector(".review-message");
    button.disabled = true;

    try {
      const response = await fetch(form.action, {
        method: "POST",
        headers: { Accept: "application/json" },
        body: new FormData(form),
      });
      const data = await response.json();

      // Erreurs du serveur
      if (!response.ok) {
        message.textContent = Object.values(data.errors).join(" ");
        button.disabled = false;
        return;
      }

      addReview(data.review);
      document.querySelector(".shop-review-count").textContent = `${data.count} avis`;

      // On désactive le formulaire après l'envoi
      for (const field of form.querySelectorAll("select, textarea")) {
        field.disabled = true;
      }
      message.textContent = data.message;
    } catch (error) {
      message.textContent = "Impossible de publier l’avis. Réessayez.";
      button.disabled = false;
    }
  });
}

// Ajoute la carte de l'avis en haut de la liste
function addReview(review) {
  let list = document.querySelector(".shop-review-list");

  // Premier avis
  if (!list) {
    list = document.createElement("ol");
    list.className = "shop-review-list";
    document.querySelector(".shop-reviews__empty").replaceWith(list);
  }

  const item = document.createElement("li");
  item.innerHTML = `
    <article class="shop-review-card">
      <header>
        <span class="shop-review-avatar" aria-hidden="true"></span>
        <div class="shop-review-author"><p></p><time></time></div>
        <p class="shop-review-score"><span aria-hidden="true">★</span> <span></span>/5</p>
      </header>
      <p class="shop-review-text"></p>
    </article>`;

  // textContent
  item.querySelector(".shop-review-avatar").textContent = review.name.charAt(0);
  item.querySelector(".shop-review-author p").textContent = review.name;
  item.querySelector("time").textContent = review.date;
  item.querySelector(".shop-review-score span:last-child").textContent = review.rating;
  item.querySelector(".shop-review-text").textContent = review.comment;

  list.prepend(item);
}