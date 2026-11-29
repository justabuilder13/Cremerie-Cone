/**
 * Gère l’affichage, l’ajout et la suppression de groupes de champs.
 */
class RepeatableFields extends HTMLElement {
  #container;
  #items = [];
  #minimum = 1;
  #visibleCount = 0;
  #addButton;
  #removeButton;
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

    const containerSelector =
      this.getAttribute("container-selector") || "fieldset";
    const itemSelector =
      this.getAttribute("item-selector") || ":scope > div";

    try {
      this.#container = this.querySelector(containerSelector);
      this.#items = Array.from(
        this.#container?.querySelectorAll(itemSelector) || [],
      ).filter((item) => item instanceof HTMLElement);
    } catch (error) {
      console.error("<repeatable-fields> contient un sélecteur invalide.", error);
      return;
    }

    if (!(this.#container instanceof HTMLElement)) {
      console.error(
        "<repeatable-fields> ne contient pas le conteneur attendu.",
      );
      return;
    }

    if (this.#items.length === 0) {
      console.error("<repeatable-fields> ne contient aucun groupe de champs.");
      return;
    }

    this.#minimum = this.#readMinimum();
    this.#visibleCount = this.#findInitialCount();

    this.#items.forEach((item, index) => {
      item.hidden = index >= this.#visibleCount;
    });

    this.#addButton = this.#createButton(
      this.getAttribute("add-label") || "Ajouter",
      this.getAttribute("add-class") || "button button--secondary",
    );
    this.#removeButton = this.#createButton(
      this.getAttribute("remove-label") || "Supprimer",
      this.getAttribute("remove-class") || "button button--danger",
    );

    this.#addButton.addEventListener("click", () => {
      this.#addItem();
    });
    this.#removeButton.addEventListener("click", () => {
      this.#removeItem();
    });

    this.#container.append(this.#addButton, this.#removeButton);
    this.#initialized = true;
    this.#updateButtons();
  }

  /**
   * Lit et limite le nombre minimal de groupes visibles.
   *
   * @returns {number} Nombre minimal de groupes
   */
  #readMinimum() {
    const value = Number.parseInt(this.getAttribute("minimum") || "", 10);

    if (Number.isNaN(value)) {
      return Math.min(1, this.#items.length);
    }

    return Math.min(Math.max(value, 0), this.#items.length);
  }

  /**
   * Détermine combien de groupes doivent être visibles au chargement.
   *
   * @returns {number} Nombre initial de groupes visibles
   */
  #findInitialCount() {
    let count = this.#minimum;

    this.#items.forEach((item, index) => {
      if (this.#hasValue(item)) {
        count = Math.max(count, index + 1);
      }
    });

    return count;
  }

  /**
   * Indique si un groupe contient une valeur saisie.
   *
   * @param {HTMLElement} item Groupe de champs
   * @returns {boolean} Vrai si le groupe contient une valeur
   */
  #hasValue(item) {
    const controls = item.querySelectorAll("input, select, textarea");

    return Array.from(controls).some((control) => {
      if (control instanceof HTMLInputElement) {
        if (control.type === "hidden") {
          return false;
        }

        if (control.type === "checkbox" || control.type === "radio") {
          return control.checked;
        }

        if (control.type === "file") {
          return Boolean(control.files?.length);
        }

        return control.value.trim() !== "";
      }

      if (
        control instanceof HTMLSelectElement ||
        control instanceof HTMLTextAreaElement
      ) {
        return control.value.trim() !== "";
      }

      return false;
    });
  }

  /**
   * Crée un bouton de commande.
   *
   * @param {string} label Texte du bouton
   * @param {string} className Classes CSS du bouton
   * @returns {HTMLButtonElement} Bouton créé
   */
  #createButton(label, className) {
    const button = document.createElement("button");

    button.type = "button";
    button.className = className;
    button.textContent = label;

    return button;
  }

  /**
   * Affiche le prochain groupe disponible.
   *
   * @returns {void}
   */
  #addItem() {
    if (this.#visibleCount >= this.#items.length) {
      return;
    }

    const item = this.#items[this.#visibleCount];

    item.hidden = false;
    this.#visibleCount++;
    this.#updateButtons();

    item.querySelector("input, select, textarea")?.focus();
  }

  /**
   * Efface et cache le dernier groupe visible.
   *
   * @returns {void}
   */
  #removeItem() {
    if (this.#visibleCount <= this.#minimum) {
      return;
    }

    this.#visibleCount--;

    const item = this.#items[this.#visibleCount];

    this.#clearItem(item);
    item.hidden = true;
    this.#updateButtons();
  }

  /**
   * Efface les contrôles d’un groupe supprimé.
   *
   * @param {HTMLElement} item Groupe de champs
   * @returns {void}
   */
  #clearItem(item) {
    const controls = item.querySelectorAll("input, select, textarea");

    for (const control of controls) {
      if (control instanceof HTMLInputElement) {
        if (control.type === "checkbox" || control.type === "radio") {
          control.checked = false;
        } else {
          control.value = "";
        }
      } else if (control instanceof HTMLSelectElement) {
        control.selectedIndex = 0;
      } else if (control instanceof HTMLTextAreaElement) {
        control.value = "";
      } else {
        continue;
      }

      control.setCustomValidity("");
      control.dispatchEvent(new Event("change", { bubbles: true }));
    }
  }

  /**
   * Actualise la visibilité des boutons de commande.
   *
   * @returns {void}
   */
  #updateButtons() {
    this.#addButton.hidden = this.#visibleCount >= this.#items.length;
    this.#removeButton.hidden = this.#visibleCount <= this.#minimum;
  }
}

customElements.define("repeatable-fields", RepeatableFields);
