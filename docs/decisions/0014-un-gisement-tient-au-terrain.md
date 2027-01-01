# 0014 : un gisement tient au terrain

Une ferme peut ouvrir partout et ne s'épuise jamais. Une extraction a un lieu et une fin.

- **Ce qui est sorti est compté par terrain**, dans `Monde.Gisements`, et pas dans le bâtiment : revendre un site le détruit, et le racheter
  l'aurait rempli. La map dit ce que le sol contenait au départ, et ne change toujours pas (décision 0004).
- **Un produit dit s'il s'extrait**, par son `site` dans `config/produits.yaml`, qui donne aussi le nom du bâtiment. Aucun id de matière n'est
  dans le code : le fer ou le cuivre ne demanderont qu'une ligne.
- **L'extraction est un genre à part**, pas une ferme sans météo : elle a ses frais, et la map la refuse pour ce qui se cultive.
- **Elle ne tire rien au sort.** Une map sans gisement garde donc les mêmes tirages, et la même partie.
- **« Vide » est un état du bâtiment**, et c'est lui qui annule ses frais.
- **Un gisement vidé n'est plus à vendre** : ce serait un terrain payé pour rien.
- **La durée affichée suit la veille**, pas la capacité : un site que son atelier freine dure plus longtemps, et c'est ce que le joueur vit.
- **Sur la France, les gisements des concurrents sont sans fin.** Ils n'achètent pas de terrain : un gisement vide laisserait leurs rayons
  vides pour toujours, dans des villes où ils seraient les seuls à vendre.

Conséquences :
- Une partie d'avant le format 9 se lit telle quelle. Elle garde sa map, donc elle n'a pas de gisement : le verre, la vaisselle et la carafe
  sont au catalogue, mais leurs matières n'y existent pas. C'est aussi le cas de Trois villes et de Deux rives.
- Quand les rivaux achèteront des terrains (0007), leurs gisements pourront avoir une fin.
