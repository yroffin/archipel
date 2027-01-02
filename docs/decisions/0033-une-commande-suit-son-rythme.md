# 0033 : une commande suit son rythme

Une commande acceptée prenait tout ce que faisait l'atelier, même avec le temps devant elle. Les boutiques se vidaient, et l'écran le signalait comme une faute du joueur.

- **Chaque jour, elle prend une part égale de ce qui reste**, pour finir deux jours avant la date (`avance`, dans `config/commandes.yaml`). Ces deux jours absorbent une panne : ensuite,
  la part se recalcule, et monte toute seule.
- **La part tient compte de ce que l'atelier a fait la veille.** Avec une grosse réserve et un atelier lent, des parts égales auraient laissé partir la réserve aux boutiques, et la
  commande aurait été manquée. Elle prend donc tout de suite ce que l'atelier n'aura pas le temps de refaire. Au même rythme que la veille, elle est livrée à temps chaque fois
  qu'elle l'était avant.
- **Plusieurs ateliers donnent selon ce qu'ils ont.** Vider le premier, puis le suivant, aurait vidé les boutiques du premier.
- **« Livrer au plus vite » se choisit commande par commande, et se défait.** Un concurrent ne s'en sert pas.

Conséquences :
- Le format des parties passe à 24. Dans une partie plus ancienne, ce qui reste à livrer suit la nouvelle règle.
- **L'argent arrive plus tard**, car une commande se paie à la dernière unité. Mesuré sur la France, 16 graines, 45 jours, avec un robot qui accepte tout ce qu'il fabrique : une
  faillite à son rythme (graine 4, jour 15), et une au plus vite (graine 15, jour 14). Au début, la caisse descend souvent plus bas à son rythme.
- Sur un an, aucune commande n'est manquée. La caisse finit à 470 000, 464 000 et 418 000 € pour les graines 1 à 3, contre 469 000, 435 000 et 404 000 € au plus vite.
