// Trouver le champ qui contient la ville: selectionne la page -> trouver l'élément de city
const city = document.querySelector("#city");

// Trouver le formulaire qui contient le champ transmis par l'utilisateur
const form = city.closest("form");

// Preparer et Soumetttre le formulaire
city.addEventListener("change", () => {
  form.requestSubmit();
});