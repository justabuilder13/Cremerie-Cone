# Division des tâches

Ce document présente la répartition des tâches par étape pour les volets UX/UI et JavaScript du projet Cône Fraise.

---

## UX/UI appliqué au projet

### Équipe UX/UI

- Justin Lachapelle-Lévesque
- Jacob Giasson
- Dmytro Makarenko

### Étape 1 — Charte graphique et personas

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Direction et réalisation de la charte graphique : typographies, tailles de police, palette de couleurs (HEX, RVB et CMJN) et système de boutons. Création des personas client et propriétaire. |
| **Jacob Giasson** | Définition des combinaisons de couleurs et des contrastes accessibles (WCAG AA) pour les thèmes clair et sombre. Conception de la grille adaptée aux différents formats d’écran. |
| **Dmytro Makarenko** | Conception des petits éléments de l’interface. |

### Étape 2 — Conception et intégration des pages

Les consignes portent sur la liste et la recherche de crèmeries (`/`), Mes crèmeries (`/shops/owned`) et Mes favoris (`/shops/favorites`), en versions ordinateur et mobile. La répartition des fichiers CSS ci-dessous reprend les contributions indiquées par l’équipe.

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Intégration et mise en forme dans `forms.css`, `dark-mode.css`. Mise en forme du bouton de thème, définition des couleurs dans `:root` et importation des polices. |
| **Jacob Giasson** | Intégration et mise en forme dans `style.css` et `shops.css`. Création des variables d’espacement dans `:root`. |
| **Dmytro Makarenko** | Intégration et mise en forme dans `navigation.css` et `favorites.css`. Réalisation d’une grande partie du CSS global selon la charte graphique. |

### Étape 3

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Modifier ou supprimer une crèmerie (/shops/{id}/edit) , permettre de mettre à jour les informations d’une crèmerie ou de la supprimer de la plateforme. |
| **Jacob Giasson** | Ajouter une crèmerie (/shops/create) , qui permet aux utilisateurs d’ajouter une nouvelle crèmerie avec ses informations dans la base de données. |
| **Dmytro Makarenko** | Se connecter (/login) et créer un compte (/register) , permettre aux utilisateurs de créer un compte et de se connecter pour accéder aux fonctionnalités réservées aux membres. |

## Étape 4 - Intégration des pages UX/UI

| Membre                     | Contribution                                                                                 |
| -------------------------- | -------------------------------------------------------------------------------------------- |
| Justin Lachapelle-Lévesque | Détails d’une crèmerie (\`/shops/{id}\`) + Écrire un avis (\`/shops/{id}/reviews/create\`).  |
| Dmytro Makarenko            | Détails du compte (\`/user\`) + Modifier le compte (\`/user/edit\`).                        |
| Jacob Giasson               | Modifier le mot de passe (\`/user/password\`) + Supprimer le compte (\`/user/delete\`).     |

> **NOTE :** Justin Bourdon ne fait pas partie de l’équipe UX/UI. Sa contribution concerne uniquement le volet programmation ci-dessous.

---

## Programmation de l’interface Web 2 — JavaScript

### Équipe de programmation

- Justin Lachapelle-Lévesque
- Jacob Giasson
- Justin Bourdon
- Dmytro Makarenko

### Étape 1 — Fonctionnalités de base

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Développement de `nav.js` : thème du système par défaut et bouton pour changer manuellement de thème. |
| **Jacob Giasson** | Développement de `search.js` : affichage de l’historique lors d’une nouvelle recherche et conservation avec `localStorage`. |
| **Justin Bourdon** | Développement de `images.js` : un champ d’image affiché au départ, avec ajout et suppression de champs, pour un minimum de 1 et un maximum de 3. |
| **Dmytro Makarenko** | Développement de `password.js` : bouton pour afficher ou masquer les mots de passe. |

### Étape 2 — Fonctionnalités complémentaires

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Développement de `cities.js` : filtrage des villes selon la province sélectionnée dans les formulaires de création et de modification d’une crèmerie. |
| **Jacob Giasson** | Développement de `reviews.js` : ajout d’un avis sur la page de détails d’une crèmerie sans rechargement, puis retrait du formulaire après l’ajout. |
| **Justin Bourdon** | Développement de `proximity.js` : tri des crèmeries du plus proche au plus éloigné, avec transmission de la latitude et de la longitude de l’utilisateur au serveur. Validation et aperçu des adresses d’image avec `decode()`. |
| **Dmytro Makarenko** | Développement de `favoris.js` : ajout et retrait des favoris sans rechargement, mise à jour du libellé du bouton et de l’action du formulaire, puis affichage d’un message de confirmation. |

## Étape 3 — Fonctionnalités avancées

| Membre                     | Contribution                                                                                                              |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| Justin Lachapelle-Lévesque | Adaptation de `/api/cities` au nouveau format JSON.                                                                       |
| Dmytro Makarenko           | Validation du mot de passe lors de la création d’un compte.                                                               |
| Jacob Giasson              | Développement de la recherche, du filtrage et du tri des crèmeries sur la page d’accueil.                                 |
| Justin Bourdon             | Refactorisation du JavaScript existant, gestion des erreurs et utilisation de l’API `URL` pour la gestion des paramètres. |

## Étape 4 - Création d’éléments personnalisés réutilisables en JavaScript

| Membre                     | Contribution                                                                                                              |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| Jacob Giasson              | <password-toggle> : afficher et masquer le mot de passe.                                                                  |
| Dmytro Makarenko           | <image-preview> : aperçu d'image à partir d'une URL + <repeatable-fields> : ajout et suppression de champs répétés.       |
| Justin Lachapelle-Lévesque | <search-history> : historique de recherche persistant + <favorite-toggle> : ajout et retrait de favoris sans rechargement.|
| Justin Bourdon             | <live-search> : recherche, filtrage et tri sans rechargement.                                                             |
