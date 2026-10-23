const VALIDATION_URL = "/api/account/password/validate";
const VALIDATION_DELAY = 300;

main();

/**
 * Initialise la validation progressive du mot de passe.
 *
 * @returns {void}
 */
function main() {
  const input = document.querySelector("#password");
  const feedback = document.querySelector("#password-validation-feedback");

  if (
    !(input instanceof HTMLInputElement) ||
    !(feedback instanceof HTMLParagraphElement)
  ) {
    return;
  }

  let timeoutID;
  let requestController;

  input.addEventListener("input", () => {
    window.clearTimeout(timeoutID);
    requestController?.abort();

    removeServerError(input);
    renderFeedback(input, feedback, "", "idle");

    if (input.value === "") {
      return;
    }

    timeoutID = window.setTimeout(() => {
      requestController = new AbortController();

      updatePasswordFeedback(
        input,
        feedback,
        requestController.signal,
      );
    }, VALIDATION_DELAY);
  });
}

/**
 * Demande la validation du mot de passe et actualise la rétroaction.
 *
 * @param {HTMLInputElement} input Champ du mot de passe
 * @param {HTMLParagraphElement} feedback Élément de rétroaction
 * @param {AbortSignal} signal Signal permettant d'annuler la requête
 * @returns {Promise<void>}
 */
async function updatePasswordFeedback(input, feedback, signal) {
  try {
    const result = await validatePassword(input.value, signal);

    if (result.valid) {
      renderFeedback(input, feedback, "Mot de passe valide!", "valid");
      return;
    }

    renderFeedback(
      input,
      feedback,
      result.field_errors.password,
      "invalid",
    );
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") {
      return;
    }

    console.error("Impossible de valider le mot de passe :", error);
    renderFeedback(
      input,
      feedback,
      "Impossible de vérifier le mot de passe pour le moment.",
      "error",
    );
  }
}

/**
 * Envoie le mot de passe au point d'accès de validation.
 *
 * @param {string} password Mot de passe à valider
 * @param {AbortSignal} signal Signal permettant d'annuler la requête
 * @returns {Promise<PasswordValidationResult>} Résultat de la validation
 */
async function validatePassword(password, signal) {
  const response = await fetch(VALIDATION_URL, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ password }),
    signal,
  });

  if (response.status !== 200 && response.status !== 422) {
    throw new Error(`Erreur HTTP ${response.status}`);
  }

  const result = await response.json();

  if (
    typeof result.valid !== "boolean" ||
    (!result.valid &&
      typeof result.field_errors?.password !== "string")
  ) {
    throw new Error("Réponse JSON invalide");
  }

  return result;
}

/**
 * Affiche la rétroaction et actualise l'état accessible du champ.
 *
 * @param {HTMLInputElement} input Champ du mot de passe
 * @param {HTMLParagraphElement} feedback Élément de rétroaction
 * @param {string} message Message à afficher
 * @param {"idle" | "valid" | "invalid" | "error"} state État de validation
 * @returns {void}
 */
function renderFeedback(input, feedback, message, state) {
  feedback.textContent = message;
  feedback.dataset.state = state;
  feedback.hidden = message === "";

  if (state === "valid") {
    input.setAttribute("aria-invalid", "false");
  } else if (state === "invalid") {
    input.setAttribute("aria-invalid", "true");
  } else {
    input.removeAttribute("aria-invalid");
  }
}

/**
 * Retire l'ancien message produit par la validation du serveur.
 *
 * @param {HTMLInputElement} input Champ du mot de passe
 * @returns {void}
 */
function removeServerError(input) {
  document.querySelector("#password-error")?.remove();

  const describedBy = input
    .getAttribute("aria-describedby")
    ?.split(/\s+/)
    .filter((id) => id !== "password-error");

  if (describedBy?.length) {
    input.setAttribute("aria-describedby", describedBy.join(" "));
  }
}

/**
 * @typedef {object} PasswordValidationResult
 * @property {boolean} valid Indique si le mot de passe est valide
 * @property {{password: string}} [field_errors] Erreurs associées aux champs
 */
