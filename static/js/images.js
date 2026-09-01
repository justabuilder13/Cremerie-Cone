//premiere etape ce que je dois faire, 1 chap d<image visible, ajouter champ avec java, supprimer champ js et respecter minimum 1 maximum 3

const image1 = document.querySelector("#image1_url");
const fieldset = image1.closest("fieldset");
const imageFields = fieldset.querySelectorAll("div");

let numberOfImages = 1;

imageFields[1].hidden = true;
imageFields[2].hidden = true;
// etape 2 add bouton add image en cliquand bouton (note perso utilité,
//quand click sur bouton ajouter une image, ça affiche image 2, reclique meme bouton
// et Choix image 3 apparait, impossible afficher une 4ieme image
const addButton = document.createElement("button");
addButton.type = "button";
addButton.textContent = "Ajouter une image";

fieldset.append(addButton);

// console.log("images.js fonctionne"); test personnel pas besoin

// etape 3 ici, ajouter - supprimer une image
const removeButton = document.createElement("button");
removeButton.type = "button";
removeButton.textContent = "Supprimer une image";
removeButton.hidden = true;

fieldset.append(removeButton);

//etape 4 apparaitre - supprimer lors ajout
addButton.addEventListener("click", () => {
  if (numberOfImages < 3) {
    imageFields[numberOfImages].hidden = false;
    numberOfImages++;
    removeButton.hidden = false;
  }

  if (numberOfImages === 3) {
    addButton.hidden = true;
  }
});

removeButton.hidden = false;

//etape 5 devoir programmer suppression
removeButton.addEventListener("click", () => {
  if (numberOfImages > 1) {
    numberOfImages--;
    imageFields[numberOfImages].hidden = true;
    addButton.hidden = false;
  }

  if (numberOfImages === 1) {
    removeButton.hidden = true;
  }
});
