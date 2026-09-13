document.querySelectorAll('input[type="password"]').forEach((input, index) => {
    if (input.closest('.password-field')) return;

    const field = document.createElement('div');
    const button = document.createElement('button');
    const label = input.labels?.[0]?.cloneNode(true);

    label?.querySelectorAll('span').forEach((hint) => hint.remove());
    const fieldName = label?.textContent.trim().replace(/\s+/g, ' ') || 'Mot de passe';

    if (!input.id) input.id = `password-input-${index + 1}`;

    field.className = 'password-field';
    button.type = 'button';
    button.className = 'password-toggle';
    button.setAttribute('aria-controls', input.id);
    button.innerHTML = `
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true" focusable="false">
            <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z" />
            <circle cx="12" cy="12" r="3" />
            <path class="password-toggle__slash" d="m3 3 18 18" />
        </svg>
        <span>Afficher</span>
    `;

    input.before(field);
    field.append(input, button);

    function updateButton() {
        const visible = input.type === 'text';
        const action = visible ? 'Masquer' : 'Afficher';
        button.querySelector('span').textContent = action;
        button.setAttribute('aria-label', `${action} : ${fieldName}`);
        button.classList.toggle('is-visible', visible);
    }

    button.addEventListener('pointerdown', (event) => {
        if (document.activeElement === input) event.preventDefault();
    });

    button.addEventListener('click', () => {
        const start = input.selectionStart;
        const end = input.selectionEnd;
        const direction = input.selectionDirection;

        input.type = input.type === 'password' ? 'text' : 'password';
        updateButton();

        if (start !== null && end !== null) {
            requestAnimationFrame(() => input.setSelectionRange(start, end, direction));
        }
    });

    function hidePassword() {
        input.type = 'password';
        updateButton();
    }

    input.form?.addEventListener('reset', hidePassword);
    window.addEventListener('pageshow', (event) => {
        if (event.persisted) hidePassword();
    });

    updateButton();
});
