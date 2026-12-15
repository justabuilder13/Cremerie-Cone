// Aperçu de l'image
const fileInputs = document.querySelectorAll('.shop-images input[type="file"]');
const types = ["image/jpeg", "image/png", "image/webp"];
const maxSize = 2 * 1024 * 1024; // 2 Mo

for (const input of fileInputs) {
  const preview = document.querySelector(`[data-preview-for="${input.id}"]`);
  const error = document.querySelector(`#${input.id}-load-error`);
  const keep = input.form.querySelector(`[name="${input.id}_keep"]`);
  const saved = preview.getAttribute("src");

  input.addEventListener("change", () => {
    const file = input.files[0];
    error.hidden = true;

    // Mauvais type ou trop gros
    if (file && (!types.includes(file.type) || file.size > maxSize)) {
      error.textContent = "Choisissez une image JPG, PNG ou WebP de 2 Mo maximum.";
      error.hidden = false;
      input.value = "";
    }

    if (input.files[0]) {
      // Nouveau fichier
      preview.src = URL.createObjectURL(input.files[0]);
      preview.hidden = false;
    } else if (keep && keep.value === "1") {
      // Image déjà enregistrée
      preview.src = saved;
      preview.hidden = false;
    } else {
      // Aucune image
      preview.removeAttribute("src");
      preview.hidden = true;
    }
  });

  // Pas une vraie image
  preview.addEventListener("error", () => {
    if (input.files[0]) {
      error.textContent = "Choisissez une image JPG, PNG ou WebP de 2 Mo maximum.";
      error.hidden = false;
      input.value = "";
      preview.removeAttribute("src");
      preview.hidden = true;
    }
  });
}