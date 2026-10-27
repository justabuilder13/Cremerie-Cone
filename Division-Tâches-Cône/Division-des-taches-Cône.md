# Division des tâches

Ce document présente la répartition des tâches par étape pour les volets UX/UI et JavaScript du projet Cône Fraise.

---

## UX/UI appliqué au projet

### Équipe UX/UI

- Justin Lachapelle-Lévesque
- Jacob Giasson
- Dmytro Makarenko

### Étape 1 - Charte graphique et personas

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Direction et réalisation de la charte graphique : typographies, tailles de police, palette de couleurs (HEX, RVB et CMJN) et système de boutons. Création des personas client et propriétaire. |
| **Jacob Giasson** | Définition des combinaisons de couleurs et des contrastes accessibles (WCAG AA) pour les thèmes clair et sombre. Conception de la grille adaptée aux différents formats d'écran. |
| **Dmytro Makarenko** | Conception des petits éléments de l'interface. |

### Étape 2 - Conception et intégration des pages

Les consignes portent sur les pages suivantes, en versions ordinateur et mobile :

- Liste et recherche de crèmeries (`/`)
- Mes crèmeries (`/shops/owned`)
- Mes favoris (`/shops/favorites`)

La répartition des fichiers CSS ci-dessous reprend les contributions indiquées par l'équipe.

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Intégration et mise en forme dans `forms.css` et `dark-mode.css`. Mise en forme du bouton de thème, définition des couleurs dans `:root` et importation des polices. |
| **Jacob Giasson** | Intégration et mise en forme dans `style.css` et `shops.css`. Création des variables d'espacement dans `:root`. |
| **Dmytro Makarenko** | Intégration et mise en forme dans `navigation.css` et `favorites.css`. Réalisation d'une grande partie du CSS global selon la charte graphique. |

### Étape 3 - Fonctionnalités des pages

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Modification et suppression d'une crèmerie (`/shops/{id}/edit`). Permettre aux utilisateurs de mettre à jour les informations d'une crèmerie ou de la supprimer de la plateforme. |
| **Jacob Giasson** | Ajout d'une crèmerie (`/shops/create`). Permettre aux utilisateurs d'ajouter une nouvelle crèmerie et d'en enregistrer les informations dans la base de données. |
| **Dmytro Makarenko** | Connexion (`/login`) et création d'un compte (`/register`). Permettre aux utilisateurs de créer un compte et de se connecter pour accéder aux fonctionnalités réservées aux membres. |

### Étape 4 - Intégration des pages UX/UI

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Détails d'une crèmerie (`/shops/{id}`) et création d'un avis (`/shops/{id}/reviews/create`). |
| **Dmytro Makarenko** | Détails du compte (`/user`) et modification du compte (`/user/edit`). |
| **Jacob Giasson** | Modification du mot de passe (`/user/password`) et suppression du compte (`/user/delete`). |

> **Note :** Justin Bourdon ne fait pas partie de l'équipe UX/UI. Sa contribution concerne uniquement le volet programmation JavaScript présenté ci-dessous.

---

## Programmation de l'interface Web 2 - JavaScript

### Équipe de programmation

- Justin Lachapelle-Lévesque
- Jacob Giasson
- Justin Bourdon
- Dmytro Makarenko

### Étape 1 - Fonctionnalités de base

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Développement de `nav.js` : détection du thème du système par défaut et bouton permettant de changer manuellement de thème. |
| **Jacob Giasson** | Développement de `search.js` : affichage de l'historique lors d'une nouvelle recherche et conservation de cet historique avec `localStorage`. |
| **Justin Bourdon** | Développement de `images.js` : affichage initial d'un champ d'image, avec possibilité d'ajouter et de supprimer des champs, pour un minimum de 1 et un maximum de 3. |
| **Dmytro Makarenko** | Développement de `password.js` : bouton permettant d'afficher ou de masquer les mots de passe. |

### Étape 2 - Fonctionnalités complémentaires

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Développement de `cities.js` : filtrage des villes selon la province sélectionnée dans les formulaires de création et de modification d'une crèmerie. |
| **Jacob Giasson** | Développement de `reviews.js` : ajout d'un avis sur la page de détails d'une crèmerie sans rechargement de la page, puis retrait du formulaire après l'ajout. |
| **Justin Bourdon** | Développement de `proximity.js` : tri des crèmeries de la plus proche à la plus éloignée et transmission de la latitude et de la longitude de l'utilisateur au serveur. Validation et aperçu des adresses d'image avec `decode()`. |
| **Dmytro Makarenko** | Développement de `favoris.js` : ajout et retrait des favoris sans rechargement de la page, mise à jour du libellé du bouton et de l'action du formulaire, puis affichage d'un message de confirmation. |

### Étape 3 - Fonctionnalités avancées

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Adaptation de `/api/cities` au nouveau format JSON. |
| **Dmytro Makarenko** | Validation du mot de passe lors de la création d'un compte. |
| **Jacob Giasson** | Développement des fonctionnalités de recherche, de filtrage et de tri des crèmeries sur la page d'accueil. |
| **Justin Bourdon** | Refactorisation du JavaScript existant, gestion des erreurs et utilisation de l'API `URL` pour la gestion des paramètres. |

### Étape 4 - Création d'éléments personnalisés réutilisables en JavaScript

| Membre | Contribution |
| --- | --- |
| **Jacob Giasson** | Développement de `<password-toggle>` : afficher et masquer le mot de passe. |
| **Dmytro Makarenko** | Développement de `<image-preview>` : aperçu d'une image à partir d'une URL. Développement de `<repeatable-fields>` : ajout et suppression de champs répétés. |
| **Justin Lachapelle-Lévesque** | Développement de `<search-history>` : historique de recherche persistant. Développement de `<favorite-toggle>` : ajout et retrait de favoris sans rechargement de la page. |
| **Justin Bourdon** | Développement de `<live-search>` : recherche, filtrage et tri sans rechargement de la page. |