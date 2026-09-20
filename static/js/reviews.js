main();

/** 
@returns {void}
*/

function main() {

    const link = document.querySelector("a[href$='/reviews/create']");
    if (link === null) {
        return;
    }

    link.addEventListener("click", (event) => {
        event.preventDefault();
        console.log("Clic intercepté");
    });
}