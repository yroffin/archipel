# 0018 : les événements ont leur propre hasard

Une foire, une mode, une canicule ou une panne arrivent au hasard. Ce hasard ne doit pas changer la météo d'une partie en cours.

- **`Monde.Sort` est un second état de tirage**, à côté de `Hasard`, qui reste celui des récoltes. Les deux partent de la graine et passent
  par `Tirer`. Les commandes (étape 0018 du plan) pourront se servir de `Sort`, ou avoir le leur.
- **Un événement garde son effet et ses dates** dans `Monde.Aleas`. Changer `config/evenements.yaml` ne touche que les suivants : ce qui est
  annoncé au joueur reste vrai.
- **Rien n'est défait à la fin.** La demande et les récoltes se calculent chaque jour à partir des événements en cours. Quand il n'y en a
  plus, le calcul est celui d'avant, sans reste d'arrondi.
- **Il ne touche que ce qui existe** : une famille ou un produit qui se vend déjà, des fermes ou des extractions ouvertes. Une foire de ce que
  personne ne vend n'aurait servi à personne en 17 jours.
- **Une ville annoncée est déjà prise** : la foire de la semaine prochaine empêche une panne aujourd'hui. Une mode est à part, car elle n'est à
  aucune ville.
- **« Panne » est un état du bâtiment**, à côté de « Vide » et d'« Arrêt » : il garde ses frais, et rien ne sort du sol.
- **Les rivaux ne lisent pas `Aleas`.** Ils réagissent à leurs rayons vides, comme avant.
- **Le type s'appelle `Alea`** dans le code : `Evenement` y est déjà une ligne du journal.

Conséquences :
- Le format des parties passe à 11. Une partie plus ancienne reçoit son hasard à la lecture, et garde sa météo.
- Sur une map à un niveau, les bâtiments ne sont à aucune ville : une canicule ou une panne les touche tous, et occupe toutes les villes.
