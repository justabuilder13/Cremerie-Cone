# Cône (équipe Fraise)

## Membres

- Jacob Giasson
- Justin Bourdon
- Justin Lachapelle-Lévesque
- Dmytro Makarenko

## Documents

- [Charte graphique et personas](https://www.figma.com/design/d7nslF2ns0KFvq3X1YKpmy/Graphic-Chart-User-Persony---Cr%C3%A8merie-Cone?node-id=0-1&t=heOspJ2FfQstCbPU-1)
- [Division des tâches](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/main/Division-T%C3%A2ches-C%C3%B4ne/Division-des-taches-C%C3%B4ne.md)

## Branches du projet

- [Branche principale — `main`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/main)
- [Code de base sans CSS ni JavaScript](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/code-base)
- [CSS global du site Web](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/prof/ajouter-css)
- [Thèmes clair et sombre — `nav.js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/nav.js)
- [Historique de recherche — `search.js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/search.js)
- [Gestion des images — `images.js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/images.js)
- [Affichage des mots de passe — `password.js`](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/feature/password.js)
- [Pages Supplémentaires — `cities.js`, `favorite.js`, `reviews.js` ](https://teaching.maximepigeon.com/32f-ma/cone-fraise/src/branch/prof/etape-2)

> Ce document sera mis à jour selon l’avancement du projet.
=======
# Cone

Pour démarrer le serveur :

```sh
docker compose up
```

Pour peupler la base de données :

```sh
docker compose run --rm seed
```

Les comptes de démonstration utilisent tous le mot de passe `demo1234` :

| Nom              | Courriel              |
| ---------------- | --------------------- |
| Camille Tremblay | `camille@example.com` |
| Alex Nguyen      | `alex@example.com`    |
| Sofia Benali     | `sofia@example.com`   |
| Thomas Roy       | `thomas@example.com`  |

Pour réinitialiser la base de données :

```sh
docker compose run --rm reset
```
>>>>>>> feature/code-base
