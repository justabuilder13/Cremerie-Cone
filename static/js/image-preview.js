/**
 * Valide l'URL d'une image et affiche un aperçu.
 *
 * @param {HTMLInputElement} input
 * @returns {Promise<void>}
 */
async function updateImagePreview(input) {
  const url = input.value.trim();
  const container = input.parentElement;

  if (!container) {
    return;
  }

  let preview = container.querySelector(`[data-preview-for="${input.id}"]`);

  // crée l'aperçu si il existe pas
  if (!(preview instanceof HTMLImageElement)) {
    preview = document.createElement("img");
    preview.dataset.previewFor = input.id;
    preview.alt = "Aperçu l'image";
    preview.hidden = true;

    input.after(preview);
  }

  // cache l'aperçu si l'url est vide
  if (!url) {
    preview.removeAttribute("src");
    preview.hidden = true;
    input.setCustomValidity("");
    return;
  }

  const image = new Image();
  image.src = url;

  try {
    // attend de voir si l'image peut être décoder
    await image.decode();

    preview.src = url;
    preview.hidden = false;
    input.setCustomValidity("");
  } catch {
    // url n'est pas une image valide
    preview.removeAttribute("src");
    preview.hidden = true;
    input.setCustomValidity("L'adresse ne contient pas une image valide.");
  }
}

/**
 * Initialise les aperçus des images.
 *
 * @returns {void}
 */
function initializeImagePreviews() {
  const inputs = document.querySelectorAll(
    "#image1_url, #image2_url, #image3_url",
  );

  for (const input of inputs) {
    if (!(input instanceof HTMLInputElement)) {
      continue;
    }

    // vérifie l'image quand l'url change
    input.addEventListener("change", () => {
      void updateImagePreview(input);
    });

    // affiche aussi les images déja présente
    if (input.value.trim()) {
      void updateImagePreview(input);
    }
  }
}

initializeImagePreviews();
