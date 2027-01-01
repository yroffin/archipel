# 0008 : la version suit l'impact

Un navigateur peut garder une ancienne page, et un problème signalé doit dire à quelle version on jouait.

- La version est MAJEUR.MINEUR.CORRECTIF, et commence à 0.1.0. Elle est affichée à côté du nom du jeu.
- `VERSION` contient MAJEUR.MINEUR, changé à la main dans le commit qui le mérite. Le correctif est le nombre de commits depuis :
  `outils/version.sh` le calcule.
- L'impact pour le joueur décide. Majeur : une partie enregistrée ne se lit plus, ou quelque chose disparaît ; avant 1.0, c'est un
  mineur. Mineur : il peut faire ou voir quelque chose de nouveau. Sinon, ne pas toucher à `VERSION`.

Conséquences : la CI a besoin de tout l'historique, et le script refuse une copie partielle plutôt que de compter faux. Regrouper des
commits à la fusion ferait baisser le numéro : fusionner `develop` avec un commit de fusion.
