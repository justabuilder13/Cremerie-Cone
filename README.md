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
