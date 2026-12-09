// Aperçu de l'image quand on entre une URL
const urlInputs = document.querySelectorAll('.shop-images input[type="url"]');

for (const input of urlInputs) {
  const preview = document.querySelector(`[data-preview-for="${input.id}"]`);
  const error = document.querySelector(`#${input.id}-load-error`);

  function showPreview() {
    preview.hidden = true;
    error.hidden = true;

    if (input.value.trim() === "") {
      preview.removeAttribute("src");
      return;
    }

    preview.src = input.value.trim();
  }

  // L'image a chargé : on l'affiche
  preview.addEventListener("load", () => {
    preview.hidden = false;
  });

  // L'image n'a pas chargé : on affiche une erreur
  preview.addEventListener("error", () => {
    if (input.value.trim() === "") {
      return;
    }
    error.textContent = "Cette adresse ne contient pas une image valide.";
    error.hidden = false;
  });

  input.addEventListener("change", showPreview);
  showPreview();
}