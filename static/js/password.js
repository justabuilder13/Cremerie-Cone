const passwordInputs = document.querySelectorAll('input[type="password"]');

passwordInputs.forEach((input) => {
    const button = document.createElement('button');

    button.type = 'button';
    button.textContent = 'Afficher';

    input.insertAdjacentElement('afterend', button);

    button.addEventListener('click', () => {
        const passwordIsHidden = input.type === 'password';

        input.type = passwordIsHidden ? 'text' : 'password';
        button.textContent = passwordIsHidden ? 'Masquer' : 'Afficher';
    });
});