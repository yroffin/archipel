# 0001 : un serveur Go, une page qui affiche

Le monde vit en mémoire dans un seul programme Go, qui embarque la page. La page est en React pour les panneaux et en Three.js
pour le graphe. L'état complet part au navigateur par « server-sent events » à chaque changement : il est petit, et une page en retard
ne reçoit que le dernier.

Contrairement à imperika, le temps s'arrête quand personne ne regarde : c'est un jeu solo.
