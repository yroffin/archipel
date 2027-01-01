# 0018 : honorer des commandes

## Pourquoi
Entre deux achats, le joueur regarde la caisse monter. Rien ne lui demande quelque chose aujourd'hui. Une commande est un pari court : un
produit, une quantité, une date, une prime. Elle donne une raison d'agir maintenant, et de faire des choix que les boutiques ne demandent pas.

## Ce qui change
- De temps en temps, une ville où le joueur a un bâtiment propose une commande : par exemple 900 confitures avant le jour 84, 20 % au-dessus du
  prix habituel. Trois offres au plus attendent à la fois, et chacune expire après 7 jours.
- Une commande sur trois environ porte sur un produit que le joueur ne fabrique pas encore dans cette ville : une raison d'ouvrir une chaîne.
- Le joueur l'accepte ou la laisse passer. Avant d'accepter, il voit la prime, la pénalité et ce que ses ateliers de la ville font par jour.
- Une fois acceptée, ses ateliers de la ville la livrent d'abord, et ses boutiques reçoivent le reste. C'est le prix à payer.
- Livrée à temps, elle est payée en entier. Sinon, ce qui est livré est payé au prix habituel, et une pénalité de 20 % de la commande est prise.
- Une page **Commandes**, dans la colonne, montre les offres et l'avancement. **À régler** prévient quand le rythme ne suffira pas.
- Un rival qui fabrique déjà le produit dans cette ville peut prendre une offre à partir du quatrième jour. Le journal le dit.
- Les chiffres sont dans `config/commandes.yaml` : fréquence, durée, prime, pénalité, taille.

## Critères d'acceptation
- [ ] Quand une commande est acceptée, alors ce qui sort de l'atelier lui va d'abord, et la boutique reçoit ce qui reste.
- [ ] Quand la dernière unité est livrée avant la date, alors la caisse monte du montant annoncé, une seule fois, au centime près.
- [ ] Quand la date passe, alors la pénalité est celle qui était annoncée, et le journal dit ce qui manquait.
- [ ] Quand le rythme de la veille ne suffit plus à finir à temps, alors **À régler** le dit, et un clic mène à l'atelier.
- [ ] Quand une offre apparaît, alors un atelier de niveau 1 peut la livrer dans le délai.
- [ ] Quand une offre est prise par un rival, alors elle disparaît chez le joueur.
- [ ] Quand deux parties ont la même graine et les mêmes ordres, alors elles reçoivent les mêmes commandes les mêmes jours.
- [ ] Quand une partie est enregistrée puis rechargée, alors une commande en cours garde son avancement.
- [ ] Après `make mesurer` sur la France, alors un jour prend moins de 10 ms.

## Hors sujet
Livrer depuis une autre ville (0009), négocier, une réputation auprès de chaque ville, une commande entre maisons (0010).

## À trancher avant de coder
- Le tirage des commandes ne doit pas changer la météo d'une partie en cours : un état de hasard à part, et une décision pour le dire.
- Les montants sont des propositions. Une commande doit rapporter plus que la même quantité en boutique, sans devenir le seul revenu.
