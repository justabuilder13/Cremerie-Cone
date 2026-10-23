# Cône (équipe Fraise)

## Membres

- Jacob Giasson
- Justin Bourdon
- Justin Lachapelle-Lévesque
- Dmytro Makarenko

## Documents

- [Charte graphique et personas](https://www.figma.com/design/d7nslF2ns0KFvq3X1YKpmy/Graphic-Chart-User-Persony---Cr%C3%A8merie-Cone?node-id=0-1&t=heOspJ2FfQstCbPU-1)
- [Division des tâches](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/main/Division-T%C3%A2ches-C%C3%B4ne/Division-des-taches-C%C3%B4ne.md)

## Démarrer le projet

Pour démarrer le serveur :

```sh
docker compose up
```

Pour peupler la base de données :

```sh
docker compose run --rm seed
```

Pour réinitialiser la base de données :

```sh
docker compose run --rm reset
```

### Comptes de démonstration

Tous les comptes utilisent le mot de passe `demo1234`.

| Nom              | Courriel              |
| ---------------- | --------------------- |
| Camille Tremblay | `camille@example.com` |
| Alex Nguyen      | `alex@example.com`    |
| Sofia Benali     | `sofia@example.com`   |
| Thomas Roy       | `thomas@example.com`  |

## Branches du projet

### Principale

| Branche | Contenu |
| ------- | ------- |
| [`main`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/main) | Version à jour du projet |

### Étape 1

| Branche | Contenu |
| ------- | ------- |
| [`feature/nav.js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/nav.js) | Thèmes clair et sombre |
| [`feature/search.js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/search.js) | Historique de recherche |
| [`feature/images.js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/images.js) | Gestion des images |
| [`feature/password.js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/password.js) | Affichage des mots de passe |
| [`etape-1-correction`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/etape-1-correction) | Corrections de l'étape 1 |

### Étape 2

| Branche | Contenu |
| ------- | ------- |
| [`feature/cities.js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/cities.js) | Page des villes |
| [`feature/favoris.js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/favoris.js) | Page des favoris |
| [`feature/reviews.js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/reviews.js) | Page des avis |
| [`prof/correction-etape-2-js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/prof/correction-etape-2-js) | Correction de l'étape 2 (professeur) |

### Étape 3

| Branche | Contenu |
| ------- | ------- |
| [`prof/etape-3-js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/prof/etape-3-js) | Base de l'étape 3 (professeur) |
| [`feature/login-register`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/login-register) | Connexion et inscription |
| [`ajout-cremerie`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/ajout-cremerie) | Ajout d'une crèmerie |
| [`feature/shop-edit-delete`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/shop-edit-delete) | Modification et suppression d'une crèmerie |
| [`feature/proximity.js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/proximity.js) | Crèmeries à proximité |
| [`feature/cities-json`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/cities-json) | Données des villes en JSON |
| [`feature/css-final`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/css-final) | CSS final du site |

> Ce document sera mis à jour selon l'avancement du projet.