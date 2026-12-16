# API

Les adresses que le JavaScript appelle avec fetch(). Les réponses sont en JSON.

| Méthode | Adresse | Sert à | Connecté |
|---|---|---|---|
| GET | /api/stores | Chercher et filtrer les crèmeries | Non |
| POST | /api/cities | Les villes d'une province | Non |
| POST | /api/account/password/validate | Vérifier un mot de passe | Non |
| POST | /shops/{id}/favorite | Ajouter aux favoris | Oui |
| POST | /shops/{id}/favorite/delete | Retirer des favoris | Oui |
| POST | /shops/{id}/reviews | Publier un avis | Oui |

## Exemples

Villes d'une province : on envoie { "province_id": "10" } et on reçoit { "cities": [ { "id": 171, "name": "Montréal" } ] }

Ajouter aux favoris : on reçoit { "favorite": true, "message": "Crèmerie ajoutée aux favoris." }

Publier un avis : on envoie rating (1 à 5) et comment, et on reçoit { "message": "Merci pour votre avis!", "count": 3 }

Tri par proximité : GET /api/stores?sort=proximity&latitude=45.55&longitude=-73.55. Chaque crèmerie a alors une distance en km. Sans latitude et longitude valides, le tri se fait par nom.

En cas d'erreur, le serveur répond avec le code 422 et un message.
