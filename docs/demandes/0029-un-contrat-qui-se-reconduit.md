# 0029 : un contrat qui se reconduit

## Pourquoi
Un contrat local dure 60 jours, et se renouvelle à la main dans ses 7 derniers jours. À la vitesse ×5, ces 7 jours passent en 3 secondes. Le manquer arrête l'atelier, et il faut
recommencer pour chaque matière, tous les deux mois. « Peu de réglages » dit le contraire (`docs/PLAN.md`).

## Ce qui change
- **Un contrat signé se reconduit tout seul** pour 60 jours, avec la même quantité, au prix que le producteur propose ce jour-là.
- Un bouton **Ne pas reconduire** l'arrête à la fin de la période en cours. Il sert à tout moment, et **Reconduire** l'annule.
- La fiche de l'atelier dit « Reconduit tout seul le jour 241 » ou « Finit le jour 241 ». Avant de signer, elle dit que le contrat se reconduit et comment l'arrêter.
- Le journal ne prévient 7 jours avant que si le contrat coûte pour rien, parce qu'une partie a été perdue la veille faute de place, ou si le joueur a choisi de l'arrêter.
- Seule la période en cours est due : vendre l'atelier ou changer son produit ne paie jamais plus de 60 jours.
- **Si la caisse est négative le jour de la reconduction**, le contrat s'arrête, et le journal le dit.

## Critères d'acceptation
- [ ] Quand un contrat arrive à sa fin sans ordre du joueur, alors il repart pour 60 jours, sans un jour sans livraison.
- [ ] Quand le joueur a choisi de ne pas le reconduire, alors il finit le jour dit, et rien n'est payé ensuite.
- [ ] Quand le joueur change d'avis avant la fin, alors il se reconduit de nouveau.
- [ ] Quand le prix du producteur a changé, alors la nouvelle période le prend, et le journal donne les deux prix.
- [ ] Quand la caisse est négative ce jour-là, alors il ne se reconduit pas.
- [ ] Quand un atelier se vend, alors seuls les jours de la période en cours se paient.
- [ ] Quand on reprend une partie d'avant, alors ses contrats finissent le jour prévu, et le bouton **Reconduire** est là.

## Hors sujet
Changer la quantité ou rompre un contrat en cours, plusieurs durées au choix, des contrats pour les concurrents.

## Pour coder
Une seule donnée de plus dans `Achat`, et un nouveau `format`. La décision 0019 et « Se fournir ailleurs », dans `docs/regles.md`, sont à compléter.
