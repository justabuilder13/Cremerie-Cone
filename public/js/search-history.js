// SearchHistory prend les propriété de l'élément personalisé HTML
class SearchHistory extends HTMLElement {
    connectedCallback() {
        this.input = this.querySelector("input");

        // Si y'a pas de champ dans la balise, on arrête
        if (!this.input) {
            console.error("<search-history> doit contenir un <input>.");
            return;
        }

        this.list = document.createElement("ul");
        this.list.className = "search-history__list";
        this.list.hidden = true;
        this.append(this.list);

        this.input.addEventListener("focus", () => {
            this.showHistory();
        });

        this.input.addEventListener("input", () => {
            this.showHistory();
        });

        // Sauvegarde la recherche quand on envoie le formulaire
        this.input.form.addEventListener("submit", () => {
            this.saveTerm(this.input.value);
            this.list.hidden = true;
        });

        // Ferme la liste si on clique ailleurs
        document.addEventListener("click", (event) => {
            if (!this.contains(event.target)) {
                this.list.hidden = true;
            }
        });
    }

    // Affiche les recherches qui contiennent ce qui est recherché
    showHistory() {
        const query = this.input.value.trim().toLowerCase();
        const terms = this.readHistory().filter((term) =>
            term.toLowerCase().includes(query)
        );

        const items = terms.map((term) => {
            const item = document.createElement("li");
            const button = document.createElement("button");

            button.type = "button";
            button.textContent = term;

            button.addEventListener("click", () => {
                this.input.value = term;
                this.list.hidden = true;
            });

            item.append(button);
            return item;
        });

        this.list.replaceChildren(...items);
        this.list.hidden = items.length === 0;
    }

    // Lire l'historique dans le stockage local
    readHistory() {
        try {
            const stored = JSON.parse(localStorage.getItem("searchHistory"));
            return Array.isArray(stored) ? stored : [];
        } catch {
            return [];
        }
    }

    // Ajoute une recherche
    saveTerm(term) {
        const cleaned = term.trim();

        if (!cleaned) {
            return;
        }

        const others = this.readHistory().filter(
            (item) => item.toLowerCase() !== cleaned.toLowerCase()
        );

        localStorage.setItem(
            "searchHistory",
            JSON.stringify([cleaned, ...others].slice(0, 5))
        );
    }
}

// On défini la classe SearchHistory comme un élément personnalisé HTML 
customElements.define("search-history", SearchHistory);