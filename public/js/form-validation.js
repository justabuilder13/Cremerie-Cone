// Validation des formulaires avant l'envoi
for (const form of document.querySelectorAll("form[data-validate]")) {
  form.addEventListener("submit", (event) => {
    let valid = true;

    for (const field of form.querySelectorAll("input, select, textarea")) {
      if (!validateField(field)) {
        valid = false;
      }
    }

    // Au moins une case cochée
    for (const group of form.querySelectorAll("fieldset[data-required]")) {
      if (!validateGroup(group)) {
        valid = false;
      }
    }

    // On bloque l'envoi et on va à la première erreur
    if (!valid) {
      event.preventDefault();
      form.querySelector('[aria-invalid="true"]')?.focus();
    }
  });

  // On revérifie un champ quand il change
  form.addEventListener("change", (event) => {
    const group = event.target.closest("fieldset[data-required]");
    if (group) {
      validateGroup(group);
    } else {
      validateField(event.target);
    }
  });

  // Pendant qu'on tape, on efface l'erreur dès que le champ est bon
  // (sinon le bouton bouge au moment du clic)
  form.addEventListener("input", (event) => {
    if (event.target.getAttribute("aria-invalid") === "true") {
      validateField(event.target);
    }
  });
}

// Vérifie un champ et affiche son erreur
function validateField(field) {
  if (field.type === "checkbox" || field.type === "hidden" || !field.id) {
    return true;
  }

  const value = field.value.trim();
  const max = field.getAttribute("maxlength");
  const linked = field.dataset.requiredIf ? document.getElementById(field.dataset.requiredIf) : null;
  let message = "";

  if (field.required && value === "") {
    message = "Ce champ est obligatoire.";
  } else if (linked && linked.value.trim() !== "" && value === "") {
    message = "Ce champ est obligatoire avec l’URL.";
  } else if (max && value.length > Number(max)) {
    message = `Maximum ${max} caractères.`;
  } else if (field.type === "url" && value !== "" && !/^https?:\/\/\S+$/.test(value)) {
    message = "L’adresse doit commencer par https://";
  }

  showError(field, field.id + "-error", message);
  return message === "";
}

// Vérifie qu'au moins une case est cochée
function validateGroup(group) {
  const checked = group.querySelector("input:checked");
  const message = checked ? "" : group.dataset.message;
  showError(group, group.dataset.required + "-error", message);
  return message === "";
}

// Affiche ou efface le message
function showError(element, errorId, message) {
  let error = document.getElementById(errorId);

  if (!error) {
    error = document.createElement("p");
    error.className = "form-error";
    error.id = errorId;
    element.after(error);
  }

  error.textContent = message;
  error.hidden = message === "";

  if (message) {
    element.setAttribute("aria-invalid", "true");
    element.setAttribute("aria-describedby", errorId);
  } else {
    element.removeAttribute("aria-invalid");
  }
}