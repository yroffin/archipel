# 0000 : un nom définitif, et des euros

## Pourquoi
« Archipel & Compagnie » était provisoire et date des îles du début : le jeu se passe maintenant en France, où l'on compte en euros.
La documentation cite aussi imperika, le projet dont le squelette est parti. Le jeu doit se présenter seul.

## Ce qui change
**Le nom** devient « Pignon sur rue » partout où on le lit : l'onglet du navigateur, le bandeau, le message de démarrage, le `README.md`
et l'en-tête de la CI. La présentation du `README.md` parle de la France, et non plus d'un pays imaginaire.

**La monnaie** devient l'euro. Un écu vaut un euro : aucun montant ne change.
- À l'écran et dans le journal : « 8,00 € ».
- Dans le code : `Ecus` devient `Euros`. Dans `docs/regles.md`, `docs/creer-une-map.md` et `config/produits.yaml` : des euros.

**Les mentions d'imperika** disparaissent du `README.md` et des décisions 0001 et 0009. Le reste de ces décisions ne change pas.

## Critères d'acceptation
- [ ] Quand un montant de 800 centimes est affiché dans un panneau ou dans le journal, alors on lit « 8,00 € ».
- [ ] Quand un montant est négatif, alors on lit « -12,00 € ».
- [ ] Quand on cherche « écu » dans les sources, alors il ne reste que les parties témoins de `testdata/`, qui ne changent jamais.
- [ ] Quand on cherche « imperika » ou « Archipel & Compagnie » dans le dépôt, alors il n'y a plus rien, cette fiche mise à part.
- [ ] Quand une partie commencée avant est reprise, alors la caisse et les prix sont les mêmes. Les anciennes lignes du journal gardent
  « écus » jusqu'à ce qu'elles s'effacent.

## Hors sujet
- **Le nom technique `archipel`** : dépôt, module Go, programme, image et `docker-compose.yml`. Changer le volume `archipel-donnees`
  ferait repartir d'une partie vide. Un joueur ne voit aucun de ces noms.
- Des prix crédibles en euros : un pain à 8 € est trop cher, mais tous les prix sont revus en 0002.
- Le message du commit `200f8f8`, qui cite imperika : l'enlever obligerait à réécrire l'historique.
