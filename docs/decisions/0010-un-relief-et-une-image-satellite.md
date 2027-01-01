# 0010 : un relief et une image satellite sous la carte

La carte plate de la décision 0005 était lisible, mais pas belle. Une map peut maintenant donner un relief et l'image qui l'habille.

- Les décisions 0003 et 0005 tiennent toujours : le jeu est un graphe, et le relief est un décor sans aucune règle.
- Une image a ses propres couleurs : c'est la seule exception à `theme.css`. Elles sont préparées par l'outil, jamais dans la page.
- L'image satellite brute est trop sombre pour lire les noms : l'outil l'éclaircit et la voile.
- Les montagnes sont grossies 7 fois. À 12 fois, les frontières devenaient des falaises. Le terrain est aplani sous chaque ville.
- `make carte-france` télécharge et prépare les deux images. Le jeu n'appelle toujours pas Internet.
- Une partie garde le nom des images et leur cadre, pas les images : 1 Mo dans chaque sauvegarde ne servirait à rien. Si un fichier
  manque, la carte plate reste.
- Une partie commencée avant le relief prend celui de sa map, si les contours sont les mêmes : rien d'autre ne change pour elle.
- Pas de photo aérienne dans les villes. Essayée, elle noyait les noms et les liens, et posait des fermes en plein centre : un plateau de
  ville est un schéma, sans échelle.

Sources : altitudes de l'IGN (Licence Ouverte), mosaïque Sentinel-2 de 2016 par EOX (CC-BY 4.0). Les mosaïques d'EOX à partir de 2018
sont écartées : leur usage commercial est interdit.
