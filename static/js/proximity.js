/**
 * Détermine la position actuelle de l'utilisateur.
 *
 * @returns {Promise<GeolocationPosition>}
 */
function getCurrentPosition() {
  return new Promise((resolve, reject) => {
    navigator.geolocation.getCurrentPosition(
      (position) => resolve(position),
      (error) => reject(error),
    );
  });
}

/**
 * Ajoute l'option de tri par proximité.
 *
 * @param {HTMLSelectElement} sortSelect
 * @returns {void}
 */
function addProximityOption(sortSelect) {
  const existingOption = sortSelect.querySelector('option[value="proximity"]');

  if (existingOption !== null) {
    return;
  }

  const option = document.createElement("option");
  option.value = "proximity";
  option.textContent = "Proximité";

  sortSelect.append(option);
}

/**
 * Construit l'URL de recherche à partir du formulaire
 * et de la position de l'utilisateur.
 *
 * @param {HTMLFormElement} form
 * @param {GeolocationPosition} position
 * @returns {URL}
 */
function createProximityURL(form, position) {
  const url = new URL(form.action);
  const formData = new FormData(form);

  for (const [name, value] of formData) {
    url.searchParams.append(name, value);
  }

  url.searchParams.set("latitude", position.coords.latitude);

  url.searchParams.set("longitude", position.coords.longitude);

  return url;
}

/**
 * Crée l'élément utilisé pour afficher les erreurs.
 *
 * @param {HTMLFormElement} form
 * @returns {HTMLParagraphElement}
 */
function createErrorElement(form) {
  const errorElement = document.createElement("p");

  errorElement.id = "proximity-error";
  errorElement.setAttribute("role", "alert");
  errorElement.hidden = true;

  form.prepend(errorElement);

  return errorElement;
}

/**
 * Efface l'erreur de géolocalisation.
 *
 * @param {HTMLParagraphElement} errorElement
 * @returns {void}
 */
function clearPositionError(errorElement) {
  errorElement.textContent = "";
  errorElement.hidden = true;
}

/**
 * Affiche une erreur de géolocalisation.
 *
 * @param {HTMLParagraphElement} errorElement
 * @returns {void}
 */
function displayPositionError(errorElement) {
  errorElement.textContent =
    "Impossible d’obtenir votre position. Vérifiez que la géolocalisation est autorisée.";

  errorElement.hidden = false;
}

/**
 * Soumet la recherche avec la position de l'utilisateur.
 *
 * @param {HTMLFormElement} form
 * @param {HTMLParagraphElement} errorElement
 * @returns {Promise<void>}
 */
async function submitWithPosition(form, errorElement) {
  clearPositionError(errorElement);

  try {
    const position = await getCurrentPosition();
    const url = createProximityURL(form, position);

    location.href = url.href;
  } catch (error) {
    displayPositionError(errorElement);
    console.error(error);
  }
}

/**
 * Initialise le tri par proximité.
 *
 * @returns {void}
 */
function main() {
  const sortSelect = document.querySelector("#sort");
  const form = document.querySelector(".shop-search");

  if (
    !(sortSelect instanceof HTMLSelectElement) ||
    !(form instanceof HTMLFormElement)
  ) {
    return;
  }

  addProximityOption(sortSelect);

  const errorElement = createErrorElement(form);

  sortSelect.addEventListener("change", () => {
    clearPositionError(errorElement);
  });

  form.addEventListener("submit", (event) => {
    if (sortSelect.value !== "proximity") {
      return;
    }

    event.preventDefault();
    submitWithPosition(form, errorElement);
  });
}

main();
