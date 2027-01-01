# 0017 : les alertes se lisent dans l'état du jour

L'écran doit dire ce qui cloche, et pourquoi. Le journal le disait déjà, mais comme une suite d'événements : rien n'y montre ce qui dure
encore, ni ce qui a cessé.

- **Le serveur relit la journée à chaque état envoyé** (`alertes.go`), et n'en garde rien. Une alerte disparaît d'elle-même avec sa cause :
  il n'y a ni liste à tenir à jour, ni message à effacer. `Monde` ne change pas.
- **La page ne calcule rien.** Elle reçoit le genre du problème, le bâtiment en cause et deux chiffres, déjà triés. Elle en fait une phrase.
- **Une alerte désigne la cause, pas le symptôme.** Un rayon vide mène au fournisseur qui ne suit pas. Plusieurs boutiques privées du même
  produit, dans la même ville, ne font qu'une ligne.
- **La carte ne garde que les ruptures et les matières qui manquent**, pour toutes les villes. Le reste peut attendre d'y entrer.
- **Une chaîne se lit par produit, pas par bâtiment.** Un fournil qui sert deux chaînes apparaît dans les deux, avec le même état.

Conséquences :
- Un problème qui va et vient d'un jour à l'autre fait aller et venir sa ligne. Le journal en garde la trace.
- Un atelier durablement trop grand garde son alerte « trop de… » tant que le joueur n'y change rien : elle passe après toutes les autres.
- L'alerte donne les chiffres, pas la solution. Un conseil serait une autre demande.
