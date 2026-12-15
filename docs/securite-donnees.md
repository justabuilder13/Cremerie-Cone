# Sécurité : les données (Justin)

## Ce qu'on a vérifié

| Test | Résultat |
|---|---|
| Mettre une balise script dans un champ (XSS) | Affiché en texte, pas exécuté |
| Injection SQL dans l'adresse | Bloquée : les requêtes utilisent prepare() |
| Envoyer un fichier .php comme photo | Refusé : le serveur vérifie que c'est une vraie image |
| Envoyer un formulaire vide sans JavaScript | Le serveur affiche les erreurs |
| Ouvrir /.env | Erreur 404 |

## Faille corrigée

Problème : les dossiers du code s'ouvraient dans le navigateur. Par exemple, /views/home.php montrait le code de la page.

Correction dans .htaccess : on a ajouté config.php, controllers, models, providers, routes et views à la liste des fichiers bloqués.

Maintenant, ces fichiers donnent une erreur 404.
