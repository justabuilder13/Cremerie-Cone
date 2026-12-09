// Ajouter ou retirer les images 2 et 3
const groups = document.querySelectorAll(".shop-image");
const addButton = document.querySelector("#add-image");
const removeButton = document.querySelector("#remove-image");

if (groups.length > 0 && addButton && removeButton) {
  // Au départ : l'image 1, plus les images déjà remplies
  let visible = 1;
  groups.forEach((group, index) => {
    for (const input of group.querySelectorAll("input")) {
      if (input.value.trim() !== "") {
        visible = Math.max(visible, index + 1);
      }
    }
  });

  function update() {
    groups.forEach((group, index) => {
      group.hidden = index >= visible;
    });
    addButton.hidden = visible >= groups.length;
    removeButton.hidden = visible <= 1;
  }

  addButton.addEventListener("click", () => {
    visible++;
    update();
    groups[visible - 1].querySelector("input").focus();
  });

  // On vide les champs de la dernière image avant de la cacher
  removeButton.addEventListener("click", () => {
    for (const input of groups[visible - 1].querySelectorAll("input")) {
      input.value = "";
      input.dispatchEvent(new Event("change"));
    }
    visible--;
    update();
  });

  update();
}