const STORAGE_KEY = "searchHistory";
const MAX_HISTORY = 5;

main();

/**
 * Point d'entrée. Initialise l'historique de recherche et les événements associés
 *
 * @returns {void}
 */

function main() {
    const input = document.querySelector("#search");
    if (input === null){
        return;
    }
    const list = createHistoryList();
    input.after(list);
    input.addEventListener("focus", () => {
        showHistory(list, input);
    });
    input.form.addEventListener("submit", () => {
        saveTerm(input.value);
    });
}

/**
 * Crée la liste vide qui contiendra l'historique
 *
 * @returns {HTMLUListElement} La liste cachée, prête à être remplie
 */
function createHistoryList() {
    const list = document.createElement("ul");
    list.hidden = true;
    return list;
}

/**
 * Lit l'historique de recherche enregistré
 *
 * @returns {Array<string>} Les termes enregistrés, ou un tableau vide
 */
function readHistory() {
    const stored = localStorage.getItem(STORAGE_KEY);
    if (stored === null) {
        return [];
    }
    return JSON.parse(stored);
}

/**
 * Enregistre un terme en tête de l'historique, sans doublon
 *
 * @param {string} term Le terme recherché
 * @returns {void}
 */
function saveTerm(term) {
    const cleaned = term.trim();
    if (cleaned === "") {
        return;
    }
    const history = readHistory().filter((t) => t !== cleaned);
    const updated = [cleaned, ...history].slice(0, MAX_HISTORY);
    localStorage.setItem(STORAGE_KEY, JSON.stringify(updated));
}

/**
 * Affiche l'historique sous le champ de recherche
 *
 * @param {HTMLUListElement} list La liste de l'historique
 * @param {HTMLInputElement} input Le champ de recherche
 * @returns {void}
 */
function showHistory(list, input) {
    const history = readHistory();
    const items = history.map((term) => createHistoryItem(term, input, list));
    list.replaceChildren(...items);
    list.hidden = history.length === 0;
}

/**
 * Crée un item cliquable pour un terme de l'historique
 *
 * @param {string} term Le terme de l'historique
 * @param {HTMLInputElement} input Le champ de recherche
 * @param {HTMLUListElement} list La liste de l'historique
 * @returns {HTMLLIElement} L'item prêt à être inséré
 */
function createHistoryItem(term, input, list) {
    const item = document.createElement("li");
    const button = document.createElement("button");
    button.type = "button";
    button.textContent = term;
    button.addEventListener("click", () => {
        input.value = term;
        list.hidden = true;
    });
    item.append(button);
    return item;
}