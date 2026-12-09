// Ajouter ou retirer un favori sans recharger la page
for (const form of document.querySelectorAll(".favorite-form")) {
  form.addEventListener("submit", async (event) => {
    event.preventDefault();

    const button = form.querySelector("button");
    const message = form.querySelector(".favorite-message");
    button.disabled = true;

    try {
      const response = await fetch(form.action, {
        method: "POST",
        headers: { Accept: "application/json" },
      });

      // Session expirée : le serveur nous envoie vers la connexion
      if (response.redirected) {
        window.location.href = response.url;
        return;
      }

      if (!response.ok) {
        throw new Error(`Erreur ${response.status}`);
      }

      const data = await response.json();

      // Sur Mes favoris, on enlève la carte
      if (!data.favorite && form.hasAttribute("data-remove-card")) {
        form.closest("li").remove();
        updateCount();
        return;
      }

      // On inverse le bouton
      if (data.favorite) {
        form.action = form.action + "/delete";
        button.textContent = "Retirer des favoris";
      } else {
        form.action = form.action.replace("/delete", "");
        button.textContent = "Ajouter aux favoris";
      }
      button.setAttribute("aria-pressed", data.favorite);
      message.textContent = data.message;
    } catch (error) {
      message.textContent = "Une erreur est survenue. Réessayez.";
    } finally {
      button.disabled = false;
    }
  });
}

// Met à jour le nombre de favoris (recharge si la liste est vide)
function updateCount() {
  const count = document.querySelectorAll(".shop-card").length;
  if (count === 0) {
    location.reload();
    return;
  }
  const noun = count === 1 ? "crèmerie trouvée" : "crèmeries trouvées";
  document.querySelector(".shop-count").textContent = `${count} ${noun}`;
}