Ce projet a pour objectif de recréer certaines fonctionnalités de wget en utilisant un langage compilé (ici, Go). Il permet de télécharger des fichiers depuis Internet avec divers paramètres, notamment le changement de nom de fichier, la sauvegarde dans un répertoire spécifique, la limitation de la vitesse de téléchargement, l'exécution en arrière-plan, le téléchargement asynchrone de plusieurs fichiers et même la création d'un miroir complet d'un site web.

Table des Matières
.Fonctionnalités
.Architecture du Programme
.Installation et Exécution
.Exemples d'Utilisation
.Illustrations
.Contributions
.Licence




Reasoned about README with illustrations for 26 seconds
Voici un exemple complet de README en Markdown, intégrant des diagrammes et illustrations pour expliquer l'architecture et le fonctionnement de ton projet :

Wget Recréé
Ce projet a pour objectif de recréer certaines fonctionnalités de wget en utilisant un langage compilé (ici, Go). Il permet de télécharger des fichiers depuis Internet avec divers paramètres, notamment le changement de nom de fichier, la sauvegarde dans un répertoire spécifique, la limitation de la vitesse de téléchargement, l'exécution en arrière-plan, le téléchargement asynchrone de plusieurs fichiers et même la création d'un miroir complet d'un site web.

Table des Matières
Fonctionnalités
Architecture du Programme
Installation et Exécution
Exemples d'Utilisation
Illustrations
Contributions
Licence
Fonctionnalités
Téléchargement Simple
Télécharge un fichier à partir d'une URL et affiche :

L'heure de démarrage (format yyyy-mm-dd hh:mm:ss)
Le statut de la requête HTTP (ex. 200 OK)
La taille du fichier en octets et en unité humaine (Ko, Mo, Go)
Le chemin de sauvegarde et le nom du fichier
Une barre de progression avec le volume téléchargé, le pourcentage, la vitesse et le temps restant
Nom de Fichier Personnalisé
Utilise l'option -O pour sauvegarder le fichier sous un nom différent.

Répertoire de Sauvegarde Personnalisé
Utilise l'option -P pour sauvegarder le fichier dans un répertoire spécifique.

Limitation de la Vitesse
L'option --rate-limit permet de limiter la vitesse de téléchargement (ex. --rate-limit=400k ou --rate-limit=2M).

Téléchargement en Arrière-plan
L'option -B permet de lancer le téléchargement en arrière-plan, redirigeant la sortie vers un fichier de log (wget-log).

Téléchargement Multiple
Avec l'option -i, le programme peut lire un fichier contenant plusieurs liens et télécharger tous les fichiers de manière asynchrone.

Miroir d'un Site Web
L'option --mirror permet de télécharger l'intégralité d'un site web.
Des options complémentaires permettent de :

Rejeter certains types de fichiers avec -R (ex. -R=jpg,gif)
Exclure certains répertoires avec -X (ex. -X=/assets,/css)
Convertir les liens dans les fichiers pour une consultation hors-ligne avec --convert-links


graph TD;
    A[Start] --> B[Analyse des arguments CLI];
    B --> C{Mode de téléchargement ?};
    C -- "Fichier unique" --> D[Envoi de la requête HTTP];
    C -- "Téléchargement multiple (-i)" --> E[Lecture du fichier de liens];
    E --> F[Lancement des téléchargements asynchrones];
    C -- "Miroir (--mirror)" --> G[Début du mirroring];
    G --> H[Téléchargement du contenu HTML];
    H --> I[Analyse des liens (a, img, link)];
    I --> J[Téléchargement des ressources liées];
    D --> K[Affichage de la barre de progression];
    F --> K;
    J --> L[Sauvegarde dans la structure de répertoires];
    K --> M[Fin du téléchargement];
    L --> M;



+------------------------+
| Entrée CLI (URL, flags)|
+-----------+------------+
            |
            v
+-----------+------------+
| Analyse des options    |
+-----------+------------+
            |
            v
+-----------+------------+
| Téléchargement (selon  |
|    le mode choisi)     |
+-----------+------------+
            |
            v
+-----------+------------+
| Affichage des infos    |
|  (progression, logs)   |
+------------------------+

Installation et Exécution
1. Compilation
Assure-toi d'avoir Go installé. Clone le dépôt et compile le projet :


git clone https://github.com/ton-utilisateur/wget-recree.git
cd wget-recree
go build -o wget-recree


2. Exécution
Voici quelques exemples de commandes 


Téléchargement simple :

bash
Copy
Edit
./wget-recree https://pbs.twimg.com/media/EMtmPFLWkAA8CIS.jpg
Téléchargement avec nom personnalisé et répertoire spécifique :

bash
Copy
Edit
./wget-recree -P=~/Downloads/ -O=meme.jpg https://pbs.twimg.com/media/EMtmPFLWkAA8CIS.jpg
Limitation de la vitesse :

bash
Copy
Edit
./wget-recree --rate-limit=400k https://pbs.twimg.com/media/EMtmPFLWkAA8CIS.jpg
Téléchargement en arrière-plan :

bash
Copy
Edit
./wget-recree -B https://pbs.twimg.com/media/EMtmPFLWkAA8CIS.jpg
Téléchargement multiple depuis un fichier :

bash
Copy
Edit
./wget-recree -i=download.txt
Miroir d'un site web :

bash
Copy
Edit
./wget-recree --mirror -R=jpg,gif -X=/assets,/css --convert-links https://example.com


Exemples d'Utilisation
Exemple de sortie pour un téléchargement simple
plaintext
Copy
Edit
start at 2025-02-05 10:00:00
sending request, awaiting response... status 200 OK
content size: 56370 [~0.06MB]
saving file to: ./EMtmPFLWkAA8CIS.jpg
 55.05 KiB / 55.05 KiB [==================================================] 100.00% 1.24 MiB/s 0s

Downloaded [https://pbs.twimg.com/media/EMtmPFLWkAA8CIS.jpg]
finished at 2025-02-05 10:00:05
Exemple de barre de progression
plaintext
Copy
Edit
[====================] 100%
Téléchargé : 55.05 KiB / 55.05 KiB
Vitesse    : 1.24 MiB/s
Temps restant : 0s
Illustrations
Diagramme de l'architecture

(Remplace l'URL par le chemin vers ton image ou crée ton diagramme avec un outil de ton choix)

Schéma du processus de mirroring
plaintext
Copy
Edit


[URL de départ]
       │
       ▼
[Téléchargement du HTML]
       │
       ▼
[Analyse des liens (a, img, link)]
       │
       ▼
[Téléchargement des ressources associées]
       │
       ▼
[Sauvegarde dans un répertoire nommé d'après le domaine]
