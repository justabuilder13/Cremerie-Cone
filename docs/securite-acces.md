# Sécurité: les accès (Jacob)

## Ce qu'on a vérifié

| Test | Résultat |
|---|---|
| Un visiteur ouvre une page privée | Renvoyé à la connexion |
| Un client ouvre une page admin | Renvoyé à la connexion |
| Un admin modifie la crèmerie d'un autre | Erreur 403 |
| Un client ouvre la commande d'un autre | Erreur 403 |
| Quelqu'un ajoute `role=admin` au formulaire | Reste client |
| Les mots de passe dans la base | Hachés avec `password_hash` |

## Faille corrigée

**Problème :** le cookie de session avait pas de protection. Un autre site pouvait agir à la place d'un client connecté (faille CSRF).

**Correction** dans `index.php` :

```php
session_set_cookie_params([
    'httponly' => true,
    'samesite' => 'Lax',
    'secure' => !empty($_SERVER['HTTPS'])
]);
```

- `httponly` : le JavaScript peut plus lire le cookie.
- `samesite` : le cookie est plus envoyé quand un autre site envoie un formulaire chez nous.