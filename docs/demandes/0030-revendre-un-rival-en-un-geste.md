# 0030 : revendre les produits d'un rival en un geste

## Pourquoi
Vendre en boutique ce que fabrique un concurrent est possible depuis l'étape 0010, mais presque rien ne le montre. Il faut ouvrir la boutique, l'onglet « Rayons », puis le volet fermé
« Se fournir en gros ». L'autre entrée, « À vendre en gros », est tout en bas du marché, sous la publicité. La fiche d'un atelier rival dit « Aucun de vos bâtiments d'ici n'en a
besoin » et s'arrête là : c'est faux si une boutique a un rayon libre. Ouvrir ce rayon et choisir son fournisseur sont deux gestes, à deux endroits.

## Ce qui change
- **Le marché d'une ville** dit sur la ligne du produit « en gros dès 4,42 € », quand le joueur ne le vend pas et qu'un rival en a.
- **Un seul geste, « Revendre ici »**, depuis cette ligne, la fiche de l'atelier rival et « À vendre en gros » : on choisit la boutique, et il ouvre le rayon et prend le fournisseur.
- **Avant de valider**, on lit le prix d'achat, le prix habituel en rayon, la marge par unité et la quantité disponible.
- **Quand c'est impossible**, la raison est dite : aucune boutique dans cette ville, ou quatre rayons déjà pris, avec le lien pour y remédier.
- **Vendre son propre excédent** a son onglet, « Vente en gros », au lieu d'être sous « Liens ».
- **Le prix de gros des rivaux passe de 130 à 160 % de leur coût** (`gros.prix`) : ce geste devient facile, il ne doit pas remplacer le fait de produire.

## Critères d'acceptation
- [ ] Quand un rival vend du vin en gros à Tours et que le joueur n'en vend pas, alors la ligne « Vin » du marché donne son prix de gros et le geste « Revendre ici ».
- [ ] Quand le joueur valide, alors le rayon est ouvert et livré par ce rival dès le lendemain, sans autre geste.
- [ ] Quand une des deux parties de l'ordre est refusée, alors rien n'est fait, et la raison est dite.
- [ ] Quand aucune boutique de la ville n'a de rayon libre, alors la fiche le dit et mène à la boutique, ou à la pose d'une boutique neuve (0027).
- [ ] Quand plusieurs rivaux vendent le même produit, alors le moins cher est proposé d'abord, et l'on peut en choisir un autre.
- [ ] Quand on ouvre un atelier ou une ferme du joueur, alors « Vente en gros » est un onglet.

## Hors sujet
Acheter en gros dans une autre ville, négocier un prix, changer la façon dont les rivaux achètent (0031).

## Pour coder
Un ordre du domaine réunit `AjouterRayon` et `SeFournir` ; la page n'enchaîne pas deux appels. Aucun nouveau `format`.

## Mesures
- Sur la version 0.26, trois boutiques garnies en gros rapportaient 156 000 € de plus en un an avec `gros.prix` à 130, et 93 000 € avec 160.
- Sur la 0.29, graine 1, une boutique neuve à 3 600 €, posée au centre de Tours au jour 120 et garnie en gros de quatre produits, rapporte 127 000 € de plus en un an à 130, et 93 000
  à 160. À Angers, 80 000 et 55 000 €. Le geste reste donc une bonne affaire à 160.
