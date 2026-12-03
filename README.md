# Cône (équipe Fraise)

## Membres

- Jacob Giasson
- Justin Lachapelle-Lévesque

## Liens

- Site en ligne : https://cone-fraise.e2596219.webdevmaisonneuve.ca/
- [Charte graphique (Figma)](https://www.figma.com/design/2z8hP8XlGwZb3EnFxgfDvp/Graphic-Chart---Cr%C3%A8merie-Cone?node-id=0-1&t=TDDGzPRBUOKyZeDH-1)

## Démarrer le projet

Avec Docker Desktop ouvert, dans le dossier du projet :

```sh
cp .env.example .env
docker compose run --rm web composer install
docker compose up
```

Le site est sur http://localhost:8080. La base de données se crée et se remplit toute seule au premier démarrage (attendre environ 30 secondes).

Pour réinitialiser la base de données:

```sh
docker compose down -v
docker compose up
```

## Comptes de démonstration

Tous les comptes utilisent le mot de passe `demo1234`

| Nom               | Courriel              | Rôle   |
| ----------------- | --------------------- | ------ |
| Camille Tremblay  | `camille@example.com` | Client |
| Alex Nguyen       | `alex@example.com`    | Client |
| Justin Lachapelle | `justin@exemple.com`  | Admin  |
| Jacob Giasson     | `jacob@exemple.com`   | Admin  |