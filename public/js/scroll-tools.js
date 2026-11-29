const header = document.querySelector("header");
const search = document.querySelector(".shop-search #search");

if (header instanceof HTMLElement && search instanceof HTMLInputElement) {
  const mobile = window.matchMedia("(max-width: 48rem)");
  const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)");

  const button = document.createElement("button");

  button.type = "button";
  button.className = "scroll-tool";
  button.tabIndex = -1;
  button.setAttribute("aria-hidden", "true");

  const label = document.createElement("span");
  label.className = "scroll-tool__label";
  label.textContent = "Rechercher";

  const arrow = document.createElement("span");
  arrow.className = "scroll-tool__arrow";
  arrow.setAttribute("aria-hidden", "true");
  arrow.textContent = "↑";

  button.append(label, arrow);

  document.body.append(button);

  // Mesure la position de la navigation dans la page.
  // Le seuil reste fixe pendant le défilement.

  let threshold = 0;
  let framePending = false;
  let visible = false;

  function measureThreshold() {
    let element = header;
    let top = 0;

    while (element) {
      top += element.offsetTop;
      element = element.offsetParent;
    }

    threshold = top + header.offsetHeight;
    updateVisibility();
  }

  function updateVisibility() {
    framePending = false;

    const shouldShow = window.scrollY > threshold;

    if (shouldShow === visible) return;

    visible = shouldShow;

    // Évite de masquer un élément qui conserve le focus.
    if (!visible && document.activeElement === button) {
      button.blur();
    }

    button.classList.toggle("is-visible", visible);
    button.tabIndex = visible ? 0 : -1;
    button.setAttribute("aria-hidden", String(!visible));
  }

  function scheduleUpdate() {
    if (framePending) return;

    framePending = true;
    requestAnimationFrame(updateVisibility);
  }

  function updateLabel() {
    const label = mobile.matches
      ? "Rechercher une crèmerie"
      : "Revenir en haut de la page";

    button.setAttribute("aria-label", label);
    button.title = label;
  }

  button.addEventListener("click", () => {
    if (mobile.matches) {
      // Le focus est donné directement au clic pour permettre
      // l'ouverture du clavier sur mobile.
      search.focus({ preventScroll: true });

      search.scrollIntoView({
        behavior: "instant",
        block: "center",
      });

      return;
    }

    window.scrollTo({
      top: 0,
      behavior: reducedMotion.matches ? "instant" : "smooth",
    });
  });

  window.addEventListener("scroll", scheduleUpdate, { passive: true });
  window.addEventListener("resize", measureThreshold);
  window.addEventListener("pageshow", measureThreshold);
  mobile.addEventListener("change", updateLabel);

  const observer = new ResizeObserver(measureThreshold);
  observer.observe(header);

  updateLabel();
  measureThreshold();
}
