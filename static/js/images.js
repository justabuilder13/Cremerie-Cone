main();

/**
 * Initialise l'ajout et la suppression des champs d'image.
 *
 * @returns {void}
 */
function main() {
  const image1 = document.querySelector("#image1_url");

  if (!(image1 instanceof HTMLInputElement)) {
    return;
  }

  const fieldset = image1.closest("fieldset");

  if (!(fieldset instanceof HTMLFieldSetElement)) {
    return;
  }

  const imageFields = fieldset.querySelectorAll("div");

  if (imageFields.length !== 3) {
    return;
  }

  let numberOfImages = 1;

  for (let index = 1; index < 3; index++) {
    const input = imageFields[index].querySelector('input[type="url"]');

    if (input instanceof HTMLInputElement && input.value.trim() !== "") {
      numberOfImages = index + 1;
    }
  }

  for (let index = 1; index < 3; index++) {
    imageFields[index].hidden = index >= numberOfImages;
  }

  const addButton = document.createElement("button");

  addButton.type = "button";
  addButton.className = "button button--secondary";
  addButton.textContent = "Ajouter une image";
  addButton.hidden = numberOfImages === 3;

  fieldset.append(addButton);

  const removeButton = document.createElement("button");

  removeButton.type = "button";
  removeButton.className = "button button--danger";
  removeButton.textContent = "Supprimer une image";
  removeButton.hidden = numberOfImages === 1;

  fieldset.append(removeButton);

  addButton.addEventListener("click", () => {
    if (numberOfImages >= 3) {
      return;
    }

    imageFields[numberOfImages].hidden = false;
    numberOfImages++;

    addButton.hidden = numberOfImages === 3;
    removeButton.hidden = false;
  });

  removeButton.addEventListener("click", () => {
    if (numberOfImages <= 1) {
      return;
    }

    numberOfImages--;

    const imageField = imageFields[numberOfImages];

    imageField.hidden = true;

    const inputs = imageField.querySelectorAll("input");

    for (const input of inputs) {
      if (input instanceof HTMLInputElement) {
        input.value = "";
        input.setCustomValidity("");
      }
    }

    const preview = imageField.querySelector("img[data-preview-for]");

    if (preview instanceof HTMLImageElement) {
      preview.removeAttribute("src");
      preview.hidden = true;
    }

    addButton.hidden = false;
    removeButton.hidden = numberOfImages === 1;
  });
}
