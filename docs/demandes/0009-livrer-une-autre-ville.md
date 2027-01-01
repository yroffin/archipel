# 0009 : livrer une autre ville

## Pourquoi
Chaque ville vit seule, et la carte de France ne sert qu'à passer de l'une à l'autre. La décision 0005 annonce déjà ce transport comme
« une règle à part, avec son coût ». C'est lui qui donnera un sens à la géographie.

## Ce qui change
- Le joueur ouvre une route entre un de ses bâtiments et un autre, dans une autre ville, avec une quantité maximale par jour.
- Une livraison coûte selon la distance et la quantité, et met un jour par tranche de 200 km.
- Sur la carte, des grains circulent entre les villes reliées. Un clic sur la route montre son coût par unité livrée.
- Certaines régions produisent mieux : la map donne à une ville un bonus de récolte par produit.

## Critères d'acceptation
- [ ] Quand une route est ouverte, alors la marchandise arrive après le délai, et la caisse baisse du coût au départ.
- [ ] Quand une partie est enregistrée puis rechargée, alors ce qui est en route n'est ni perdu ni doublé.
- [ ] Quand la place manque à l'arrivée, alors l'envoi du jour est réduit d'autant, et le joueur ne paie que ce qui part.
- [ ] Quand une ville a un bonus sur le raisin, alors sa récolte monte, et pas celle des autres produits.
- [ ] Quand la caisse ne couvre pas le transport, alors rien ne part et le journal le dit.
- [ ] Quand un rival y gagne sur le coût livré, alors il peut ouvrir une route, aux mêmes conditions.
- [ ] Après `make mesurer` sur la France, alors un jour prend moins de 10 ms.

## Hors sujet
Choisir un véhicule, acheter des camions, tracer la route, les entrepôts.

## À trancher avant de coder
« Un lien reste dans sa ville » (décision 0005) devient faux. Il faut une décision qui le remplace, et qui donne une distance aux villes
d'une map sans géographie.
