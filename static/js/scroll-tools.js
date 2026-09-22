const navigation = document.querySelector("nav");
const search = document.querySelector(".shop-search #search");

if (navigation && search) {
    const mobile = window.matchMedia("(max-width: 48rem)");
    const reducedMotion = window.matchMedia(
        "(prefers-reduced-motion: reduce)"
    );

    const button = document.createElement("button");

    button.type = "button";
    button.className = "scroll-tool";
    button.tabIndex = -1;
    button.setAttribute("aria-hidden", "true");

    button.innerHTML = `
        <svg
            class="scroll-tool__search"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            aria-hidden="true"
        >
            <circle cx="10.5" cy="10.5" r="6.5"></circle>
            <path d="m16 16 4.5 4.5"></path>
        </svg>

        <span class="scroll-tool__label">Rechercher</span>

        <svg
            class="scroll-tool__arrow"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
        >
            <path d="M12 19V5M5 12l7-7 7 7"></path>
        </svg>
    `;

    document.body.append(button);

    // Mesure la position de la navigation dans la page.
    // Le seuil reste fixe pendant le défilement.
    const header = navigation.closest("header") || navigation;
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