//premiere etape ce que je dois faire, 1 chap d<image visible, ajouter champ avec java, supprimer champ js et respecter minimum 1 maximum 3

const image1 = document.querySelector("#image1_url");
const fieldset = image1.closest("fieldset");
const imageFields = fieldset.querySelectorAll("div");

let numberOfImages = 1;

imageFields[1].hidden = true;
imageFields[2].hidden = true;

// console.log("images.js fonctionne"); test personnel pas besoin
