/**
 * Affiche un aperçu de l’image indiquée dans un champ URL.
 */
class ImagePreview extends HTMLElement {
  #input;
  #preview;
  #error;
  #validationID = 0;
  #initialized = false;

  /**
   * Initialise le composant lorsqu’il est ajouté au document.
   *
   * @returns {void}
   */
  connectedCallback() {
    if (this.#initialized) {
      return;
    }

    const input = this.querySelector('input[type="url"]');

    if (!(input instanceof HTMLInputElement)) {
      console.error("<image-preview> doit contenir un champ URL.");
      return;
    }

    this.#input = input;
    this.#preview = document.createElement("img");
    this.#preview.dataset.previewFor = input.id;
    this.#preview.alt =
      this.getAttribute("preview-alt") || "Aperçu de l’image";
    this.#preview.hidden = true;

    this.#error = document.createElement("p");
    this.#error.className = "form-error";
    this.#error.setAttribute("aria-live", "polite");
    this.#error.hidden = true;

    input.after(this.#preview, this.#error);
    input.addEventListener("change", () => {
     this.#update();
    });

    this.#initialized = true;

    if (input.value.trim() !== "") {
     this.#update();
    }
  }

  /**
   * Valide l’URL et actualise l’aperçu.
   *
   *
   * @returns {Promise<void>}
   */
  async #update() {
    const url = this.#input.value.trim();
    const validationID = ++this.#validationID;

    if (url === "") {
      this.#hidePreview();
      this.#clearError();
      return;
    }

    const image = new Image();
    image.src = url;

    try {
      await image.decode();

      if (validationID !== this.#validationID) {
        return;
      }

      this.#preview.src = url;
      this.#preview.hidden = false;
      this.#clearError();
    } catch {
      if (validationID !== this.#validationID) {
        return;
      }

      const message =
        this.getAttribute("error-message") ||
        "L’adresse ne contient pas une image valide.";

      this.#hidePreview();
      this.#input.setCustomValidity(message);
      this.#input.setAttribute("aria-invalid", "true");
      this.#error.textContent = message;
      this.#error.hidden = false;

      }
  }

  /**
   * Cache l’aperçu et retire son adresse.
   *
   * @returns {void}
   */
  #hidePreview() {
    this.#preview.removeAttribute("src");
    this.#preview.hidden = true;
  }

  /**
   * Efface l’erreur associée au champ.
   *
   * @returns {void}
   */
  #clearError() {
    this.#input.setCustomValidity("");
    this.#input.removeAttribute("aria-invalid");
    this.#error.textContent = "";
    this.#error.hidden = true;
  }
}

customElements.define("image-preview", ImagePreview);
