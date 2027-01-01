# 0004 : extraire les matières du sol

## Pourquoi
Toutes les matières se cultivent, et une ferme peut ouvrir partout. Un gisement, lui, est à un endroit précis et finit par se vider : il
se choisit, se dispute et se remplace.

## Ce qui change
- Un nouveau genre de nœud, `extraction`, à côté de la ferme. Son nom suit ce qu'il extrait : carrière pour le sable et l'argile, puits
  pour le gaz.
- La map dit où sont les gisements et combien chacun contient. Sans quantité, il est sans fin.
- Un gisement est un terrain à l'usage fixé (0003), à vendre ou déjà tenu. Un terrain libre ne propose donc pas d'extraction, et une
  extraction ne change pas de produit.
- Ce qui a été extrait reste extrait, même après une revente.
- L'extraction ne dépend pas de la météo. Elle coûte plus cher à ouvrir et à entretenir qu'une ferme.
- Deux produits vendus de plus : la vaisselle (argile, gaz) et la carafe (sable et gaz → verre → carafe).
- La fiche dit combien de jours il reste au rythme actuel. Une fois vide, le site ferme et ne coûte plus rien.

## Critères d'acceptation
- [ ] Quand une extraction travaille, alors le gisement baisse d'autant, et elle ne sort jamais plus que ce qui reste.
- [ ] Quand il reste moins de 90 jours, alors le journal prévient une seule fois.
- [ ] Quand le gisement est vide, alors les frais s'arrêtent et l'atelier qui en dépend signale ce qui lui manque.
- [ ] Quand le temps est mauvais, alors la récolte baisse, et pas l'extraction.
- [ ] Quand une map confie du sable à une ferme, ou du blé à une extraction, alors elle est refusée avec une erreur claire.
- [ ] Quand le joueur choisit l'usage d'un terrain libre, alors l'extraction n'est pas proposée, et le serveur la refuse.
- [ ] Quand une extraction est revendue puis rachetée, alors le gisement contient ce qui restait, et la fiche du terrain le dit.
- [ ] Quand le joueur veut changer le produit d'une extraction, alors l'ordre est refusé.
- [ ] Quand une map n'a pas de gisement, alors elle se joue comme avant.
- [ ] Quand une partie commence sur la France, alors toute ville qui fabrique du verre ou de la vaisselle a les gisements nécessaires.

## Hors sujet
Le pétrole, le fer et le lithium (0011), la prospection, la pollution, un gisement partagé entre deux maisons.

## À trancher avant de coder
- Tant que rien ne circule entre les villes (0009), un gisement ne sert que la sienne. Sur la France, ils sont donc nombreux au début, et
  ne deviennent rares qu'avec le transport.
- Leurs emplacements sont inventés. Des lieux réels demanderaient des données ouvertes, et une ligne dans `CREDITS.md`.
