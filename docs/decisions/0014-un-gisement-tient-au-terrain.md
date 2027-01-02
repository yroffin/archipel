# 0014 : un gisement tient au terrain

Une ferme peut ouvrir partout et ne s'épuise jamais. Une extraction a un lieu et une fin.

- **Ce qui est sorti est compté par terrain**, dans `Monde.Gisements`, et pas dans le bâtiment : revendre un site le détruit, et le racheter
  l'aurait rempli. La map dit ce que le sol contenait au départ, et ne change toujours pas (décision 0004).
- **Un produit dit s'il s'extrait**, par son `site` dans `config/produits.yaml`, qui donne aussi le nom du bâtiment. Aucun id de matière n'est
  dans le code : le fer ou le cuivre ne demanderont qu'une ligne.
- **L'extraction est un genre à part**, pas une ferme sans météo : elle a ses frais, et la map la refuse pour ce qui se cultive.
- **Elle ne tire rien au sort.** Une map sans gisement garde donc les mêmes tirages, et la même partie.
- **Un gisement épuisé garde un filon**, un quart de ce que son site sait extraire, sans fin. Le site ne ferme plus : ses frais restent, il s'agrandit, se vend et se
  rachète. *Jusqu'à la version 0.29, il fermait, ne coûtait plus rien et ne revenait pas en vente. Toute la chaîne s'arrêtait alors, souvent avant la fin de la
  première année, sans autre remède que l'étranger.*
- **La richesse multiplie ce que dit la map, à la lecture.** Ni la map ni `Monde.Gisements` ne changent : régler `config/gisements.yaml` vaut aussitôt pour une
  partie en cours. Tout passe par `Monde.Reste`, jamais négatif.
- **Le filon ne se compte pas dans ce qui est extrait.** Monter la richesse plus tard rend donc tout ce qu'elle promet.
- **« Épuisé » est un état du bâtiment** qui n'arrête rien : il explique seulement pourquoi le site sort moins.
- **On prévient d'une baisse, pas d'un épuisement** : un site freiné sous son filon ne perdra rien, il n'y a donc rien à dire.
- **La durée affichée suit la veille**, pas la capacité : un site que son atelier freine dure plus longtemps, et c'est ce que le joueur vit.
- **Sur la France, les gisements des concurrents sont sans fin.** Ils ne savent pas remplacer ce qui leur manquerait : un gisement épuisé
  laisserait leurs rayons presque vides, dans des villes où ils seraient les seuls à vendre.

Conséquences :
- Une partie d'avant le format 9 se lit telle quelle. Elle garde sa map, donc elle n'a pas de gisement : le verre, la vaisselle et la carafe
  sont au catalogue, mais leurs matières n'y existent pas. C'est aussi le cas de Trois villes et de Deux rives.
- Une partie d'avant le format 26 rouvre les sites que leur gisement vide avait fermés, avec ce que la richesse leur rend, et le journal peut de nouveau prévenir.
- Quand les rivaux achèteront des terrains (0007), leurs gisements pourront avoir une fin.
