# 0002 : SQLite directement, sans PocketBase

Le jeu a un seul joueur, sur son ordinateur. Il lui faut une partie enregistrée, et ni comptes, ni interface d'administration, ni
collections. Le pilote `modernc.org/sqlite` est écrit en Go : rien d'autre à installer.

Le monde est une seule ligne JSON, avec un numéro de format. Le schéma évolue par fichiers SQL numérotés, suivis par `user_version`.
Le verrou exclusif de SQLite empêche deux serveurs d'ouvrir la même partie.

Conséquence : si le jeu devient multijoueur ou s'ouvre sur Internet, les comptes seront à écrire.
