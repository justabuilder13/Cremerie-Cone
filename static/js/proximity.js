function getCurrentPosition() {
  // transforme geolocation en Promise
  return new Promise((resolve, reject) => {
    navigator.geolocation.getCurrentPosition(resolve, reject);
  });
}

function addProximityOption(sortSelect) {
  const option = document.createElement("option");

  option.value = "proximity";
  option.textContent = "Proximité";

  sortSelect.append(option);
}

async function submitWithPosition(form) {
  try {
    // attend d'avoir la position
    const position = await getCurrentPosition();

    const url = new URL(form.action);
    const formData = new FormData(form);

    // remet les données du formulaire dans l'url
    for (const [name, value] of formData) {
      url.searchParams.append(name, value);
    }

    // ajoute la position
    url.searchParams.set("latitude", position.coords.latitude);
    url.searchParams.set("longitude", position.coords.longitude);

    location.href = url;
  } catch (error) {
    console.error("Impossible d'obtenir la position.", error);
  }
}

function initializeProximity() {
  const sortSelect = document.querySelector("#sort");
  const form = document.querySelector(".shop-search");

  // vérifie que les éléments sont présent
  if (
    !(sortSelect instanceof HTMLSelectElement) ||
    !(form instanceof HTMLFormElement)
  ) {
    return;
  }

  addProximityOption(sortSelect);

  form.addEventListener("submit", (event) => {
    // les autres tris fonctionnent normalement
    if (sortSelect.value !== "proximity") {
      return;
    }

    // attend la position avant d'envoyer
    event.preventDefault();
    submitWithPosition(form);
  });
}

initializeProximity();
// et voila
