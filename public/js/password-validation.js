// Critères du mot de passe en direct et confirmation
const password = document.querySelector("#password");
const confirmation = document.querySelector("#password_confirmation");
const criteria = document.querySelector("#password-criteria");
let timer;

if (password && criteria) {
  password.addEventListener("input", () => {
    // On attend que l'usager arrête de taper (300 ms)
    clearTimeout(timer);
    timer = setTimeout(checkPassword, 300);
    checkConfirmation();
  });
}

if (confirmation) {
  confirmation.addEventListener("input", checkConfirmation);
}

// Demande au serveur quels critères sont respectés
async function checkPassword() {
  try {
    const response = await fetch("/api/account/password/validate", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ password: password.value }),
    });
    const data = await response.json();

    // Coche chaque critère respecté
    for (const item of criteria.querySelectorAll("li")) {
      item.classList.toggle("is-valid", data.criteria[item.dataset.rule]);
    }
  } catch (error) {
    criteria.dataset.error = "true";
  }
}

// Les deux mots de passe doivent être pareils
function checkConfirmation() {
  if (!confirmation || confirmation.value === "") {
    return;
  }

  let error = document.querySelector("#password_confirmation-error");
  if (!error) {
    error = document.createElement("p");
    error.className = "form-error";
    error.id = "password_confirmation-error";
    confirmation.closest("password-toggle").after(error);
  }

  const same = password.value === confirmation.value;
  error.textContent = same ? "" : "Les mots de passe ne correspondent pas.";
  error.hidden = same;
  confirmation.setAttribute("aria-invalid", same ? "false" : "true");
}