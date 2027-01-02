# 0028 : une bourse qui ne lit que les comptes publiés

Le joueur peut acheter des actions de ses concurrents. Il fallait un cours qui ait un sens, sans livrer leurs comptes.

- **Le cours ne lit que la dernière publication.** La formule reçoit une `Cotation`, pas la maison : elle ne peut pas voir la caisse du jour. Le résultat
  en cours s'additionne à part, et ne sort du domaine qu'à la publication.
- **Une maison entre en bourse à son premier résultat, pas au jour 1.** Sans résultat, une action vaudrait 15 euros, et 116 à 137 au jour 90 : acheter
  dès le début multiplierait la mise par huit. C'est aussi ce qui arrive à une partie reprise.
  *Depuis l'étape 0023, ses 90 premiers jours ne comptent pas (`demarrage`) : il y remplit ses réserves, et publiait une perte. Tout placer chez Brumeval au jour 90 et
  revendre à partir du jour 340 donnait le million au jour 343. Coté au jour 180, il laisse de 305 000 à 415 000 € sur quatre graines, et Vantour aussi. Le démarrage se
  déduit du jour d'arrivée, déjà enregistré : le format des parties ne change pas, et une partie où personne n'est encore coté suit la nouvelle règle.*
- **Trois ans de résultat, pas cinq.** La caisse des concurrents grossit vite : avec cinq ans, le résultat cacherait tout le reste.
- **On garde la valeur de toutes les actions, pas le cours d'une seule.** Arrondi au centime, le cours d'une petite maison ne bougerait plus.
- **Le prix d'un ordre suit la courbe action par action.** Une vente fait le chemin inverse, arrondie contre le joueur : couper un ordre en morceaux ne
  rapporte rien, et un aller-retour coûte au moins ses frais.
- **Les actions ne sont ni une dépense ni un investissement.** Elles ont leur ligne dans les comptes, comme l'emprunt : sinon, un dividende gonflerait le
  résultat, donc ce que la banque accepte de prêter. L'objectif de caisse ne les compte pas non plus.
- **La bourse passe en dernier, avant l'objectif.** Tous les résultats du jour sont connus. Un dividende arrive donc après les comptes du soir, et se lit
  dans ceux du lendemain.
- **Son hasard est à part**, comme ceux des événements et des commandes : la régler ne change pas le reste d'une partie.
- **La page la demande à part du direct.** Un an de cours ne change que d'un point par jour : l'envoyer à chaque journée, à des pages qui ne le regardent
  pas, serait du gâchis.
- **Les courbes sont dessinées à la main, en SVG**, comme celles des comptes. Une étiquette qui ne trouve pas sa place sans couvrir une autre disparaît :
  son repère reste, et se lit au survol ou au clavier.

Conséquences :
- Le format des parties passe à 20. Une partie du format 19 garde tout, et ses concurrents sont cotés 90 jours après la reprise. *Depuis l'étape 0023, 180 jours.*
- Les concurrents n'achètent pas d'actions. `Porteurs` accepte déjà n'importe quelle maison, mais la valeur d'une maison devra compter ce qu'elle a des
  autres quand ils le feront (0015). *Depuis la décision 0032, ils achètent celles du joueur, et la valeur compte les actions des autres.*
