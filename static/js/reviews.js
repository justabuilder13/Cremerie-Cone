main();

/**
 * Active l'ajout d'un avis sans recharger
 * @returns {void}
 */
function main() {
    const link = document.querySelector("a[href$='/reviews/create']");
    if (link === null) {
        return;
    }

    link.addEventListener("click", async (event) => {
        event.preventDefault();

        try {
            // On va chercher le HTML de la page du formulaire
            const response = await fetch(link.href);
            if (!response.ok) {
                return;
            }
            const html = await response.text();

            // J'ai créée un élément temporaire pour avoir le formulaire
            const temp = document.createElement("div");
            temp.innerHTML = html;
            const form = temp.querySelector("form[action$='/reviews']");
            if (form === null) {
                return;
            }

            // J'ai placer le formulaire sous le lien et on le cache
            link.after(form);
            link.hidden = true;

            // On intercepte l'envoi du formulaire
            form.addEventListener("submit", async (submitEvent) => {
                submitEvent.preventDefault();

                try {
                    const sendResponse = await fetch(form.action, {
                        method: "POST",
                        body: new URLSearchParams(new FormData(form)),
                    });
                    if (sendResponse.ok) {
                        form.remove();
                    }
                } catch (error) {
                    console.error(error.message);
                }
            });
        } catch (error) {
            console.error(error.message);
        }
    });
}