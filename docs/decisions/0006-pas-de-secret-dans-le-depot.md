# 0006 : pas de secret dans le dépôt

Un agent écrit volontiers une valeur en dur « pour que ça marche », et un secret commité reste dans l'historique.

- Aucun mot de passe, clé, jeton ou adresse avec identifiants dans un fichier suivi, même pour un test ou un exemple. Un réglage
  secret viendrait d'une variable d'environnement, citée dans `.env.example` avec la valeur `A_REMPLACER`.
- gitleaks passe avant chaque commit, et sur tout l'historique dans la CI, avec la même version. `make installer` pose le hook :
  déclaré mais pas installé, il ne protège de rien.
- Un faux positif s'ajoute à `.gitleaks.toml` par sa valeur, jamais par un fichier entier.

Si un secret est commité quand même :
1. Le révoquer et en créer un autre. C'est l'étape qui compte.
2. Remplacer la valeur par une variable.
3. Ne réécrire l'historique que si le dépôt n'a jamais été partagé.
