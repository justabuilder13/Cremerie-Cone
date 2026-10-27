main();

/**
 * Initialise la gestion du formulaire des favoris.
 *
 * @returns {void}
 */
function main() {
  const form = document.querySelector(".shop-save form");

  if (!(form instanceof HTMLFormElement)) {
    return;
  }

  form.addEventListener("submit", handleFavoriteSubmit);
}

/**
 * Intercepte l'envoi du formulaire des favoris.
 *
 * @param {SubmitEvent} event Événement d'envoi du formulaire
 * @returns {Promise<void>}
 */
async function handleFavoriteSubmit(event) {
  event.preventDefault();

  const form = event.currentTarget;

  if (!(form instanceof HTMLFormElement)) {
    return;
  }

  const button = form.querySelector('button[type="submit"]');

  if (!(button instanceof HTMLButtonElement)) {
    return;
  }

  const label = button.querySelector("span");

  if (!(label instanceof HTMLSpanElement)) {
    return;
  }

  const actionURL = new URL(form.action);
  const isRemoving = actionURL.pathname.endsWith("/delete");

  button.disabled = true;

  try {
    const response = await fetch(form.action, {
      method: form.method,
      body: new FormData(form),
    });

    if (!response.ok) {
      throw new Error(`Erreur HTTP : ${response.status}`);
    }

    updateFavoriteForm(form, button, label, isRemoving);

    const message = isRemoving
      ? "Crèmerie retirée des favoris!"
      : "Crèmerie ajoutée aux favoris!";

    showMessage(message, false);
  } catch (error) {
    console.error(error);

    showMessage("Une erreur est survenue. Veuillez réessayer.", true);
  } finally {
    button.disabled = false;
  }
}

/**
 * Met à jour le formulaire après l'ajout ou le retrait d'un favori.
 *
 * @param {HTMLFormElement} form Formulaire des favoris
 * @param {HTMLButtonElement} button Bouton d'envoi du formulaire
 * @param {HTMLSpanElement} label Libellé du bouton
 * @param {boolean} isRemoving Indique si l'opération est un retrait
 * @returns {void}
 */
function updateFavoriteForm(form, button, label, isRemoving) {
  const actionURL = new URL(form.action);

  if (isRemoving) {
    actionURL.pathname = actionURL.pathname.replace(/\/delete$/, "");

    label.textContent = "Ajouter aux favoris";
  } else {
    actionURL.pathname = `${actionURL.pathname}/delete`;

    label.textContent = "Retirer des favoris";
  }

  form.action = actionURL.href;

  button.classList.toggle("is-favorite", !isRemoving);
}

/**
 * Affiche un message lié à l'opération sur les favoris.
 *
 * @param {string} text Texte à afficher
 * @param {boolean} isError Indique si le message signale une erreur
 * @returns {void}
 */
function showMessage(text, isError) {
  const previousMessage = document.querySelector("[data-favorite-message]");

  if (previousMessage !== null) {
    previousMessage.remove();
  }

  const message = document.createElement("div");

  message.dataset.favoriteMessage = "";
  message.setAttribute("role", isError ? "alert" : "status");

  const paragraph = document.createElement("p");

  paragraph.textContent = text;
  message.append(paragraph);

  const form = document.querySelector(".shop-save form");

  if (!(form instanceof HTMLFormElement)) {
    return;
  }

  form.after(message);
}
