// Bouton pour afficher ou cacher le mot de passe
class PasswordToggle extends HTMLElement {
    connectedCallback() {
        this.input = this.querySelector("input");

        // Si y'a pas de champ dans la balise, on arrête
        if (!this.input) {
            console.error("<password-toggle> doit contenir un <input>.");
            return;
        }

        // Textes du bouton ceux des attributs, sinon ceux par défaut
        this.showLabel = this.getAttribute("show-label") || "Afficher";
        this.hideLabel = this.getAttribute("hide-label") || "Masquer";

        this.button = document.createElement("button");
        this.button.type = "button";
        this.button.textContent = this.showLabel;
        this.button.setAttribute("aria-controls", this.input.id);

        this.button.addEventListener("click", () => {
            this.#toggle();
        });

        this.append(this.button);
    }

    // Change le champ entre caché et visible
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