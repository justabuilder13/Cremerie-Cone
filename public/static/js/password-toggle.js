/**
 * Bouton pour afficher ou cacher le mot de passe du champ.
 * Attributs optionnels : show-label et hide-label (textes du bouton).
 */
class PasswordToggle extends HTMLElement {
    /**
     * Crée le bouton pis l'ajoute à côté du champ.
     * @returns {void}
     */
    connectedCallback() {
        this.input = this.querySelector("input");

        if (!this.input) {
            console.error("<password-toggle> doit contenir un <input>.");
            return;
        }

        this.showLabel = this.getAttribute("show-label") || "Afficher";
        this.hideLabel = this.getAttribute("hide-label") || "Masquer";

        this.button = document.createElement("button");
        // Sinon le bouton envoie le formulaire
        this.button.type = "button";
        this.button.textContent = this.showLabel;
        this.button.setAttribute("aria-controls", this.input.id);

        this.button.addEventListener("click", () => {
            this.#toggle();
        });

        this.append(this.button);
    }

    /**
     * Montre ou cache le mot de passe.
     * @returns {void}
     */
    #toggle() {
        if (this.input.type === "password") {
            this.input.type = "text";
            this.button.textContent = this.hideLabel;
        } else {
            this.input.type = "password";
            this.button.textContent = this.showLabel;
        }
    }
}

customElements.define("password-toggle", PasswordToggle);