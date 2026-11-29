const province = document.querySelector("#province");
const city = document.querySelector("#city");

if (province && city) {
  const allCities = Array.from(city.options)
    .filter((option) => option.value !== "")
    .map((option) => ({
      value: option.value,
      text: option.textContent,
    }));

  province.addEventListener("change", async () => {
    city.replaceChildren(new Option("Choisir une ville", ""));

    if (!province.value) {
      return;
    }

    try {
      const response = await fetch("/api/cities", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          province_id: province.value,
        }),
      });

      if (!response.ok) {
        throw new Error(`Erreur HTTP ${response.status}`);
      }

      const data = await response.json();

      if (!Array.isArray(data.city_ids)) {
        throw new Error("Réponse JSON invalide");
      }

      const cityIDs = new Set(data.city_ids.map(String));

      for (const item of allCities) {
        if (cityIDs.has(item.value)) {
          city.add(new Option(item.text, item.value));
        }
      }
    } catch (error) {
      console.error("Impossible de charger les villes :", error);
      city.replaceChildren(new Option("Erreur de chargement des villes", ""));
    }
  });
}
