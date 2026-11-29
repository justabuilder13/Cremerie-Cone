(() => {
    "use strict";

    const STORAGE_KEY = "darkMode";
    const DARK_MODE_ENABLED = "enabled";
    const DARK_MODE_DISABLED = "disabled";

    /**
     * Vérifie si le système utilise le thème sombre.
     *
     * @returns {boolean} Vrai lorsque le thème système est sombre.
     */
    function systemUsesDarkMode() {
        return window.matchMedia(
            "(prefers-color-scheme: dark)"
        ).matches;
    }

    /**
     * Retourne le choix enregistré par l'utilisateur.
     *
     * @returns {boolean | null} Le choix enregistré ou null.
     */
    function getSavedDarkMode() {
        const savedDarkMode = localStorage.getItem(STORAGE_KEY);

        if (savedDarkMode === DARK_MODE_ENABLED) {
            return true;
        }

        if (savedDarkMode === DARK_MODE_DISABLED) {
            return false;
        }

        return null;
    }

    /**
     * Actualise le nom accessible du bouton.
     *
     * @param {HTMLButtonElement} button Le bouton du thème.
     * @param {boolean} darkModeEnabled L'état du mode sombre.
     * @returns {void}
     */
    function updateButton(button, darkModeEnabled) {
        const nextTheme = darkModeEnabled
            ? "thème clair"
            : "thème sombre";

        button.setAttribute(
            "aria-label",
            `Activer le ${nextTheme}`
        );

        button.setAttribute(
            "aria-pressed",
            String(darkModeEnabled)
        );
    }

    /**
     * Applique ou retire le thème sombre.
     *
     * @param {boolean} darkModeEnabled L'état du mode sombre.
     * @param {HTMLButtonElement} button Le bouton du thème.
     * @returns {void}
     */
    function applyDarkMode(darkModeEnabled, button) {
        document.body.classList.toggle(
            "darkmode",
            darkModeEnabled
        );

        updateButton(button, darkModeEnabled);
    }

    /**
     * Enregistre le choix manuel de l'utilisateur.
     *
     * @param {boolean} darkModeEnabled L'état du mode sombre.
     * @returns {void}
     */
    function saveDarkMode(darkModeEnabled) {
        const value = darkModeEnabled
            ? DARK_MODE_ENABLED
            : DARK_MODE_DISABLED;

        localStorage.setItem(STORAGE_KEY, value);
    }

    /**
     * Initialise le thème et son bouton.
     *
     * @returns {void}
     */
    function initializeDarkMode() {
        const darkModeToggle = document.querySelector(
            "#dark-mode-toggle"
        );

        if (!(darkModeToggle instanceof HTMLButtonElement)) {
            return;
        }

        const savedDarkMode = getSavedDarkMode();
        let darkModeEnabled =
            savedDarkMode ?? systemUsesDarkMode();

        applyDarkMode(darkModeEnabled, darkModeToggle);
        darkModeToggle.hidden = false;

        darkModeToggle.addEventListener("click", () => {
            darkModeEnabled = !darkModeEnabled;

            applyDarkMode(
                darkModeEnabled,
                darkModeToggle
            );

            saveDarkMode(darkModeEnabled);
        });
    }

    if (document.readyState === "loading") {
        document.addEventListener(
            "DOMContentLoaded",
            initializeDarkMode
        );
    } else {
        initializeDarkMode();
    }
})();