const STORAGE_KEY = "searchHistory";
const MAX_HISTORY = 5;

main();

/**
 * Initialise le champ et son historique.
 *
 * @returns {void}
 */
function main() {
    const input = document.querySelector("#search");

    if (!(input instanceof HTMLInputElement) || !input.form) {
        return;
    }

    // Le panneau se positionne par rapport au champ uniquement.
    const wrapper = document.createElement("div");
    wrapper.className = "search-history";

    input.before(wrapper);
    wrapper.append(input);

    const list = document.createElement("ul");
    list.className = "search-history__list";
    list.setAttribute("aria-label", "Recherches récentes");
    list.hidden = true;

    wrapper.append(list);

    function closeHistory() {
        list.hidden = true;
    }

    function showHistory() {
        const query = input.value.trim().toLocaleLowerCase("fr");
        const history = readHistory().filter((term) =>
            term.toLocaleLowerCase("fr").includes(query)
        );

        const items = history.map((term) => {
            const item = document.createElement("li");
            const button = document.createElement("button");

            button.type = "button";
            button.textContent = term;

            button.addEventListener("click", () => {
                input.value = term;
                input.focus({ preventScroll: true });
                closeHistory();
            });

            item.append(button);
            return item;
        });

        list.replaceChildren(...items);
        list.hidden = items.length === 0;
    }

    input.addEventListener("focus", showHistory);
    input.addEventListener("input", showHistory);

    // La flèche descendante permet d'accéder à l'historique.
    input.addEventListener("keydown", (event) => {
        if (event.key !== "ArrowDown") {
            return;
        }

        showHistory();

        const firstButton = list.querySelector("button");

        if (firstButton) {
            event.preventDefault();
            firstButton.focus();
        }
    });

    // Navigation entre les recherches au clavier.
    list.addEventListener("keydown", (event) => {
        const buttons = [...list.querySelectorAll("button")];
        const index = buttons.indexOf(document.activeElement);

        if (index === -1) {
            return;
        }

        if (event.key === "ArrowDown") {
            event.preventDefault();
            buttons[Math.min(index + 1, buttons.length - 1)].focus();
        }

        if (event.key === "ArrowUp") {
            event.preventDefault();

            if (index === 0) {
                input.focus();
            } else {
                buttons[index - 1].focus();
            }
        }
    });

    wrapper.addEventListener("keydown", (event) => {
        if (event.key === "Escape" && !list.hidden) {
            event.preventDefault();
            input.focus({ preventScroll: true });
            closeHistory();
        }
    });

    // Ferme le panneau quand le focus quitte le composant.
    wrapper.addEventListener("focusout", (event) => {
        if (!wrapper.contains(event.relatedTarget)) {
            closeHistory();
        }
    });

    // Ferme aussi lors d'un clic en dehors du champ.
    document.addEventListener("pointerdown", (event) => {
        if (!wrapper.contains(event.target)) {
            closeHistory();
        }
    });

    input.form.addEventListener("submit", () => {
        saveTerm(input.value);
        closeHistory();
    });
}

/**
 * Lit et vérifie l'historique enregistré.
 *
 * @returns {string[]}
 */
function readHistory() {
    try {
        const stored = JSON.parse(
            localStorage.getItem(STORAGE_KEY) ?? "[]"
        );

        if (!Array.isArray(stored)) {
            return [];
        }

        return stored
            .filter((term) => typeof term === "string")
            .map((term) => term.trim())
            .filter(Boolean)
            .slice(0, MAX_HISTORY);
    } catch {
        return [];
    }
}

/**
 * Enregistre une recherche sans doublon.
 *
 * @param {string} term Le texte recherché.
 * @returns {void}
 */
function saveTerm(term) {
    const cleaned = term.trim();

    if (!cleaned) {
        return;
    }

    const normalized = cleaned.toLocaleLowerCase("fr");

    const history = readHistory().filter(
        (item) => item.toLocaleLowerCase("fr") !== normalized
    );

    try {
        localStorage.setItem(
            STORAGE_KEY,
            JSON.stringify([cleaned, ...history].slice(0, MAX_HISTORY))
        );
    } catch {
        // La recherche reste utilisable si le stockage est indisponible.
    }
}