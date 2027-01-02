# 0022 : une banque qui prête au joueur, sans jamais saisir

Le joueur ne pouvait investir que ce qu'il avait, et le découvert était gratuit. Il peut maintenant emprunter, et un découvert se paie.

- **Ce qui est emprunté n'est ni une vente ni une dépense.** `JourDeCompte.Emprunte` est à part du résultat, comme `Investi` : sinon emprunter ferait
  paraître la maison rentable, et gonflerait le prochain plafond. Seuls les intérêts sont une dépense.
- **Les intérêts ne sont à aucune ville ni à aucun produit** : la dette est celle de la maison. Ils ont leur ligne dans les comptes par ville, et
  vont dans « Non attribué » par produit, pour que les deux totaux restent égaux (décision 0021).
- **Une mensualité fixe, en centimes entiers.** C'est la plus petite qui suffit, trouvée par dichotomie sur l'échéancier lui-même, sans puissance ni
  nombre à virgule. La dernière échéance solde le reste : la dette finit à zéro exactement. Le calendrier est celui de la banque, 12 mois de 30 jours.
- **L'emprunt garde ses chiffres.** Montant, taux et mensualité sont dans la partie : changer `config/banque.yaml` ne touche que les suivants.
  L'échéancier, lui, se recalcule.
- **Le plafond est la valeur de revente des bâtiments, plus le résultat des 90 derniers jours s'il est positif.** Une perte ne le réduit pas : les
  bâtiments garantissent le reste. Il porte sur toute la dette, et le taux monte en ligne droite de 6 à 18 % quand la dette va de zéro au plafond.
- **Rembourser en avance coûte le capital et les intérêts des jours déjà passés depuis la dernière échéance.** Sans eux, un emprunt rendu au bout de
  29 jours serait gratuit. Les intérêts des mois à venir ne sont pas dus.
- **Une échéance est toujours prise, même à découvert**, et la banque ne réclame rien d'avance si le plafond baisse, par exemple après une vente de
  bâtiment. La faillite reste la seule sanction : il n'y a ni retard, ni pénalité, ni saisie à expliquer.
- **Les intérêts d'un découvert valent pour toutes les maisons**, à 36 % par an et un centime par jour au moins. Les concurrents suivent ainsi les mêmes
  règles, même s'ils n'empruntent pas encore (0007).

Les chiffres ont été réglés en simulant un an sur la France, graine 1, avec la carafe et ses gisements ouverts le premier jour : sans emprunt, faillite au
jour 6 ; avec 5 000 € sur un an, 542 000 € et plus aucune dette. Emprunter sur un an sans rien en faire laisse moins d'argent que de ne pas emprunter.

Conséquences :
- Le format des parties passe à 15. Une partie d'avant reprend sans dette.
- Une partie reprise avec une caisse négative commence à payer des intérêts : 2 € par jour au plus, pour 2 000 € de découvert.
