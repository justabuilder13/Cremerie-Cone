// Charge les villes
const province = document.querySelector("#province");
const city = document.querySelector("#city");

async function loadCities() {
  const selected = city.value;
  city.replaceChildren(new Option("Choisir une ville", ""));

  if (!province.value) {
    return;
  }

  try {
    const response = await fetch("/api/cities", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ province_id: province.value }),
    });
    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.error);
    }

    for (const item of data.cities) {
      city.add(new Option(item.name, item.id));
    }

    // Garde la ville choisie
    city.value = selected;
    if (!city.value) {
      city.value = "";
    }
  } catch (error) {
    city.replaceChildren(new Option("Erreur de chargement des villes", ""));
  }
}

if (province && city) {
  province.addEventListener("change", loadCities);

  // Au chargement de la page
  if (province.value) {
    loadCities();
  }
}