# Division des tâches

Ce document présente la répartition des tâches pour les volets UX/UI et programmation. Ces deux volets sont liés, mais les contributions de chaque membre demeurent clairement séparées.

---

## UX/UI appliqué au projet

### Équipe UX/UI

- Justin Lachapelle-Lévesque
- Jacob Giasson
- Dmytro Makarenko

### Tâches accomplies

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Réalisation et direction de la charte graphique : sélection des typographies et des tailles de police, création de la palette de couleurs avec les codes HEX, RVB et CMJN, ainsi que conception des composants du système de boutons. Il a également créé le persona représentant la clientèle cible et celui représentant le propriétaire de l’entreprise. Finalement pour la partie #1 il a fait la conception et intégration de la page 'cities.js'. Pour la partie #2, il a  contribué à la structure et à la construction du style CSS pour la page Owned et a offert son aide pour certaines parties du CSS. |
| **Jacob Giasson** | Création des combinaisons de couleurs et de contrastes respectant les normes d’accessibilité de niveau AA des WCAG pour les thèmes clair et sombre ainsi que la conception d’une grille de mise en page adaptée aux différents formats d’écran. Conception et intégration de la page 'reviews.js'. Pour la partie #2, il a mis en place toute la fondation partagée: variables (:root + dark mode), @font-face (ABC Maxi Round + Gotham), reset, typographie, couleurs, header/nav sticky, menu mobile, formulaires, grille de cartes du répertoire, toggle dark mode, transitions de thème et breakpoints responsive. Couvre les pages / (répertoire) et sert de base à toutes les autres. |
| **Dmytro Makarenko** | Réalisation des petits éléments de l’interface du site web. Conception et intégration de la page 'favorite.js'. Pour la partie #2, il a ajouté le composant .favorite-action (bouton favori rond, état aria-pressed="true" en Lobster pink) utilisé sur la page Favorites et les pages détail.
S'ajoute par-dessus la base, sans rien modifier d'existant. |

> **NOTE :** Justin Bourdon ne fait pas partie de l’équipe UX/UI et n’a participé à aucune tâche liée à la conception visuelle, à la charte graphique, aux personas ou au design de l’interface. Sa contribution au projet se limite au volet programmation présenté ci-dessous.

---

## Programmation de l’interface Web 2

### Équipe de programmation

- Justin Lachapelle-Lévesque
- Jacob Giasson
- Justin Bourdon
- Dmytro Makarenko

### Tâches accomplies

| Membre | Contribution |
| --- | --- |
| **Justin Lachapelle-Lévesque** | Développement de `nav.js` et du système de thèmes clair et sombre. Par défaut, l’interface adopte le thème du système de l’utilisateur. Un bouton permet également d’activer ou de désactiver manuellement le mode sombre. Le bouton a été conçu selon la charte graphique et les besoins des personas client et fondateur afin d’offrir une expérience simple, intuitive et agréable dans la navigation de Cône Fraise. Il a aussi contribué au CSS du bouton, au système de couleurs défini dans `:root` et à l’importation des polices de caractères. |
| **Jacob Giasson** | Développement de `search.js` et du système d’historique de recherche. L’historique s’affiche lorsque l’utilisateur commence une nouvelle recherche et demeure accessible d’une session à l’autre grâce à l’API [`localStorage`](https://developer.mozilla.org/fr/docs/Web/API/Window/localStorage). Il a également créé les variables d’espacement définies dans le `:root` du CSS. |
| **Justin Bourdon** | Développement de `images.js` pour la gestion dynamique des champs d’images. Le groupe de champs `fieldset` affiche initialement un seul champ. JavaScript permet ensuite d’ajouter ou de supprimer des champs tout en maintenant un minimum d’un champ et un maximum de trois. |
| **Dmytro Makarenko** | Développement de `password.js`. Un bouton permet d’afficher ou de masquer les mots de passe saisis. Il a également réalisé une majeure partie du CSS global du site Web en respectant la charte graphique, la répartition des couleurs et la cohérence visuelle générale de l’interface. |

> **NOTE :** Chaque membre de l’équipe de programmation a développé une fonctionnalité JavaScript précise. Justin Lachapelle-Lévesque, Jacob Giasson et Dmytro Makarenko ont également contribué à différents aspects du CSS du projet.



