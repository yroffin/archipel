# 0024 : vendre en gros entre maisons

Une maison peut vendre son excédent à une autre, dans la même ville. C'est le premier échange entre deux caisses du jeu : il doit être juste, lisible, et le même
pour le joueur et pour ses rivaux.

- **Un `Negoce` relie un vendeur et un acheteur**, et le plateau le montre comme un lien. Il n'est pas dans la liste des liens de la map, qui restent ceux d'une
  seule maison : gratuits, et servis d'abord.
- **Le gros passe après les livraisons de toutes les maisons.** L'excédent d'un vendeur et ce qui manque à un acheteur sont alors connus, quel que soit l'ordre des
  maisons. Les vendeurs passent dans l'ordre de leur id, pas de leur maison.
- **Les parts sont égales entre les bâtiments qui achètent**, pas entre les maisons. Deux boutiques ont deux clientèles à servir. Le reste d'une division
  reste au vendeur : le donner à quelqu'un aurait demandé un ordre.
- **Une caisse trop petite achète ce qu'elle peut.** Une importation, elle, ne part pas du tout (0019) : sa quantité est une commande, celle-ci un
  plafond.
- **Le préavis lie le bâtiment.** Vendre ou transformer un bâtiment qui a des clients est refusé jusqu'à la fin du préavis. Autrement, il aurait suffi de le
  vendre pour couper un rival du jour au lendemain. Seule une faillite arrête tout d'un coup.
- **Le prix, lui, change sans préavis.** L'acheteur ne s'est engagé à rien et peut partir le jour même. Un concurrent part dès que le prix passe son plafond, à sa
  décision de la semaine.
- **Toutes les offres des concurrents sont fixées avant qu'aucun n'achète**, et ils ne lisent que les offres que tout le monde voit.
- **Leur plancher de prix suit maintenant leur coût réel**, en gros comme en rayon. La décision 0019 le prenait au catalogue, parce qu'ils n'achetaient rien. Un
  rival qui achète au-dessus du catalogue aurait vendu à perte sans le savoir.
- **Une offre réservée, absente ou trop loin donne le même refus.** Un message plus précis aurait révélé ce que le rival garde pour lui.

Mesuré sur la France, graine 1, pendant un an, aux prix de départ :

| | |
| --- | --- |
| Offres sur toute la map | 520 au jour 30, 715 au bout d'un an ; de 6 à 9 à Tours |
| Attendre sans rien faire | 399 000 €, avec ou sans le gros |
| Ouvrir à Tours, au jour 8, une boutique de fromage et de vin garnie en gros | 418 000 € : 18 000 € de plus que l'attente |
| Vendre tout son excédent à 125 % du coût | 1 500 € de ventes en gros sur l'année |

Conséquences :
- Le format des parties passe à 17. Une partie d'avant reprend sans offre ; les concurrents font les leurs à leur prochaine semaine.
- Acheter est tout de suite utile au joueur, vendre presque pas : au bout d'un an, 95 % des ateliers des rivaux sont pleins, et il y a de 0 à 4 négoces en cours
  sur toute la map. Les rivaux n'auront besoin de lui que quand ils ouvriront d'autres bâtiments (étape 0007).
- Réserver sa production pour étouffer un rival est possible, mais n'a d'effet que s'il en achète.
