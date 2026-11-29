/**
 * Affiche une erreur après un élément.
 *
 * @param {HTMLElement} element
 * @param {string} message
 * @returns {void}
 */
function displayError(element, message) {
  const errorElement = document.createElement("p");

  errorElement.setAttribute("role", "alert");
  errorElement.textContent = message;

  element.after(errorElement);
}

/**
 * Récupère le formulaire d'ajout d'un avis.
 *
 * @param {HTMLAnchorElement} link
 * @returns {Promise<HTMLFormElement>}
 */
async function getReviewForm(link) {
  const response = await fetch(link.href);

  if (!response.ok) {
    throw new Error(`Impossible de charger le formulaire : ${response.status}`);
  }

  const html = await response.text();
  const temp = document.createElement("div");

  temp.innerHTML = html;

  const form = temp.querySelector("form[action$='/reviews']");

  if (!(form instanceof HTMLFormElement)) {
    throw new Error("Le formulaire d'avis est introuvable.");
  }

  return form;
}

/**
 * Envoie un avis au serveur.
 *
 * @param {HTMLFormElement} form
 * @returns {Promise<void>}
 */
async function sendReview(form) {
  const response = await fetch(form.action, {
    method: "POST",
    body: new URLSearchParams(new FormData(form)),
  });

  if (!response.ok) {
    throw new Error(`Impossible de publier l'avis : ${response.status}`);
  }
}

main();

/**
 * Active l'ajout d'un avis sans recharger.
 *
 * @returns {void}
 */
function main() {
  const link = document.querySelector("a[href$='/reviews/create']");

  if (link === null) {
    return;
  }

  link.addEventListener("click", async (event) => {
    event.preventDefault();

    try {
      const form = await getReviewForm(link);

      link.after(form);
      link.hidden = true;

      form.addEventListener("submit", async (submitEvent) => {
        submitEvent.preventDefault();

        try {
          await sendReview(form);
          form.remove();
        } catch (error) {
          displayError(
            form,
            "Impossible de publier l'avis. Veuillez réessayer.",
          );

          console.error(error);
        }
      });
    } catch (error) {
      displayError(link, "Impossible de charger le formulaire d'avis.");

      console.error(error);
    }
  });
}
