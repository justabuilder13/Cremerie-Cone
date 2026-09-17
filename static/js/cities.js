const city = document.querySelector("#city");

const form = city.closest("form");

city.addEventListener("change", () => {
  form.requestSubmit();
});