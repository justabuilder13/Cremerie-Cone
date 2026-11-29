class FavoriteToggle extends HTMLElement {
    connectedCallback() {
        this.form = this.querySelector("form");
        this.button = this.querySelector("button");
        this.label = this.querySelector("span");

        // Si le formulaire est incomplet, on arrête
        if (!this.form || !this.button || !this.label) {
            console.error("<favorite-toggle> doit contenir un <form> avec un <button> et un <span>.");
            return;
        }

        this.form.addEventListener("submit", (event) => {
            event.preventDefault();
            this.toggle();
        });
    }

    async toggle() {
        const isRemoving = this.form.action.endsWith("/delete");

        this.button.disabled = true;

        try {
            const response = await fetch(this.form.action, {
                method: this.form.method,
                body: new FormData(this.form),
            });

            // Si la session est expirée, le serveur nous envoie vers /login
            if (response.redirected && response.url.endsWith("/login")) {
                window.location.href = "/login";
                return;
            }

            if (!response.ok) {
                throw new Error(`Erreur HTTP : ${response.status}`);
            }

            if (isRemoving) {
                this.form.action = this.form.action.replace("/delete", "");
                this.label.textContent = "Ajouter aux favoris";
                this.showMessage("Crèmerie retirée des favoris!", false);
            } else {
                this.form.action = this.form.action + "/delete";
                this.label.textContent = "Retirer des favoris";
                this.showMessage("Crèmerie ajoutée aux favoris!", false);
            }

            this.button.classList.toggle("is-favorite", !isRemoving);
        } catch (error) {
            console.error(error);
            this.showMessage("Une erreur est survenue. Veuillez réessayer.", true);
        } finally {
            this.button.disabled = false;
        }
    }

    // Affiche un message sous le bouton
    showMessage(text, isError) {
        this.querySelector("[data-favorite-message]")?.remove();

        const message = document.createElement("div");
        message.dataset.favoriteMessage = "";
        message.setAttribute("role", isError ? "alert" : "status");

        const paragraph = document.createElement("p");
        paragraph.textContent = text;

        message.append(paragraph);
        this.append(message);
    }
}

customElements.define("favorite-toggle", FavoriteToggle);