const image1 = document.querySelector("#image1_url");
const fieldset = image1.closest("fieldset");
const imageFields = fieldset.querySelectorAll("div");

let numberOfImages = 1;

imageFields[1].hidden = true;
imageFields[2].hidden = true;

console.log("images.js fonctionne");
