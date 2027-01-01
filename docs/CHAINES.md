# L'arbre des chaînes de produits

La cible, pour que chaque étape ajoute une branche sans défaire les autres. Ce qui existe vraiment est dans `config/produits.yaml`.

## Ce qui se décide quand
- **Maintenant, ici** : les produits, qui a besoin de quoi, et l'étape où chacun arrive.
- **À chaque étape** : les quantités, les prix, les capacités et les besoins des villes. Ils se règlent en jouant, pas sur le papier.
- **Une fois l'étape livrée** : `config/produits.yaml` fait foi. Si une recette a changé en route, corriger aussi ce fichier.

Un id publié ne change plus, car les parties enregistrées s'en servent. C'est la raison de choisir les noms avant de coder.

## L'arbre
```mermaid
flowchart LR
  subgraph A["Cultiver et élever"]
    ble[Blé]; lait[Lait]; raisin[Raisin]; laine[Laine]; fruit[Fruit]; betterave[Betterave]; bois[Bois]; legume[Légume]; peau[Peau]
  end
  subgraph B["Extraire"]
    sable[Sable]; argile[Argile]; gaz[Gaz]; petrole[Pétrole]; fer[Minerai de fer]; lithium[Lithium]; cuivre[Minerai de cuivre]
  end
  subgraph C["Transformer"]
    drap[Drap]; verre[Verre]; sucre[Sucre]; planche[Planche]; plastique[Plastique]; acier[Acier]; batterie[Batterie]
    papier[Papier]; cuir[Cuir]; cable[Câble]; moteur[Moteur]; circuit[Circuit]
  end
  subgraph D["Vendre"]
    pain([Pain]); fromage([Fromage]); brioche([Brioche]); vin([Vin]); manteau([Manteau]); vaisselle([Vaisselle]); carafe([Carafe])
    confiture([Confiture]); biscuit([Biscuit]); meuble([Meuble]); jouet([Jouet]); outils([Outils]); lampe([Lampe]); velo([Vélo électrique])
    soupe([Soupe]); fauteuil([Fauteuil]); chaussures([Chaussures]); livre([Livre])
    radio([Radio]); telephone([Téléphone]); frigo([Réfrigérateur]); voiture([Voiture électrique])
  end
  ble --> pain
  lait --> fromage
  ble & lait --> brioche
  raisin --> vin
  laine --> drap --> manteau
  argile & gaz --> vaisselle
  sable & gaz --> verre --> carafe
  betterave --> sucre
  fruit & sucre & verre --> confiture
  ble & lait & sucre --> biscuit
  bois --> planche --> meuble
  legume & lait --> soupe
  planche & cuir --> fauteuil
  peau --> cuir
  cuir & drap --> chaussures
  bois --> papier --> livre
  petrole --> plastique --> jouet
  fer & gaz --> acier
  acier & planche --> outils
  lithium & acier --> batterie
  verre & acier & batterie --> lampe
  cuivre & plastique --> cable
  acier & cable --> moteur
  cable & verre --> circuit
  circuit & plastique --> radio
  circuit & batterie & verre --> telephone
  acier & moteur & gaz --> frigo
  acier & moteur & batterie --> velo
  acier & moteur & batterie & circuit --> voiture
```

## Étape par étape

| Étape | Matières | À transformer | Vendu | Total |
| --- | --- | --- | --- | --- |
| aujourd'hui | blé | | pain | 2 |
| 0002 Varier | lait, raisin, laine | drap | fromage, brioche, vin, manteau | 10 |
| 0004 Extraire | sable, argile, gaz | verre | vaisselle, carafe | 16 |
| 0005 Croiser | fruit, betterave, bois, légume, peau | sucre, planche, papier, cuir | confiture, biscuit, soupe, meuble, fauteuil, chaussures, livre | 32 |
| 0011 Industrialiser | pétrole, minerai de fer, lithium | plastique, acier, batterie | jouet, outils, lampe | 41 |
| 0012 Électrifier | minerai de cuivre | câble, moteur, circuit | radio, téléphone, réfrigérateur, vélo et voiture électriques | 50 |

En tout : 16 matières, 12 produits à transformer et 22 produits vendus.

## Les matières que l'on se dispute
Un arbre intéressant a des carrefours. Ceux-ci sont voulus :
- **Le gaz** chauffe les fours : vaisselle, verre et acier en dépendent, et le réfrigérateur aussi. C'est l'énergie du jeu.
- **Le verre** part en carafes, en pots de confiture, en lampes, en téléphones ou en circuits.
- **Le bois** donne des planches ou du papier, et **la planche** va au meuble, au fauteuil ou aux outils.
- **Le lait** sert à quatre produits, **le blé** à trois.
- **L'acier**, **la batterie** et **le câble** décident de toute la grande industrie.

## Ajouter un produit
Il mérite sa place s'il crée un carrefour, demande une matière rare ou vise des clients différents. Sinon, c'est du pain sous un autre nom.

Il apparaît seul sur la page des produits, avec une caisse en bois. Sa maquette s'écrit dans `web/src/rendu/maquettes.ts`, sous son id.
