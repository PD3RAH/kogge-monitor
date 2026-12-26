# KOGGE Monitor — mode d'emploi (bêta)

KOGGE Monitor 1.1 · Richard A. Hendriksen, PD3RAH · https://koggemode.org

Autres langues : [Nederlands](MANUAL-nl.md) · [English](MANUAL-en.md) · [Deutsch](MANUAL-de.md) · [Español](MANUAL-es.md)

Choisissez la langue du programme en haut (NL, EN, DE, FR, ES, IT) ou sous *Réglages → Divers → Langue*.

## 1. Ce que c'est

KOGGE Monitor écoute en parallèle de KOGGE Chat. Vous émettez avec KOGGE Chat et laissez le
Monitor décoder l'audio d'un SDR en ligne (WebSDR, KiwiSDR, OpenWebRX) situé ailleurs dans le monde.
Chaque burst que le SDR entend est décodé : l'en-tête, les blocs de données et
le texte. Vous voyez ainsi exactement ce qu'une autre station recevrait de votre émission, sans
qu'une deuxième station soit en l'air.

Vous pouvez aussi utiliser le Monitor comme poste d'écoute : il entend alors tous ceux qui sont en
l'air avec KOGGE Chat, tient un journal d'écoute (SWL) et, si vous le souhaitez, signale sur la
carte des stations ce qu'il entend.

**Le Monitor n'émet jamais.** Il n'a ni CAT ni PTT et tourne tranquillement à côté de KOGGE Chat sur
le même ordinateur. Chaque programme a son propre port et ses propres réglages.

Le Monitor reconnaît les trois profils de KOGGE Chat : large (CHAT-W, 480 Hz), moyen (CHAT-M,
300 Hz) et étroit (CHAT-N, 187,5 Hz).

## 2. Installation

1. Téléchargez `KOGGE-Monitor-Setup-<version>.exe` sur koggemode.org ou sur la page des versions
   sur GitHub.
2. Windows affiche *« Windows a protégé votre ordinateur »* (SmartScreen) ? Cliquez sur
   **Informations complémentaires** puis sur **Exécuter quand même**. Le programme d'installation
   n'est pas encore signé numériquement.
3. Choisissez la langue de l'installateur (anglais, néerlandais, allemand, français, espagnol ou italien), puis cliquez *Suivant → J'accepte → Installer → Fermer*.
4. Lancez KOGGE Monitor depuis le menu Démarrer. Il s'ouvre dans sa propre fenêtre (une fenêtre
   d'application Edge ou Chrome).

Une version pour Chromebook (Linux) suivra bientôt.

## 3. Premier démarrage

1. **Qui écoute ?** Choisissez *Radioamateur* et entrez votre indicatif, ou choisissez *Écouteur
   (SWL)* et entrez votre numéro d'écouteur (par exemple NL-12345). En tant que radioamateur, vous
   apparaissez sur la carte comme `INDICATIF/SDR` ; le /SDR est ajouté automatiquement, pour que
   chacun voie qu'il s'agit d'un récepteur. Vous le saisissez une fois ; vous pouvez le changer plus
   tard sous *Réglages → Poste d'écoute → Modifier*.
2. **Réglages → Poste d'écoute** : le locator et la fréquence d'accord du **SDR en ligne**, pas les
   vôtres (voir chapitre 5).
3. **Réglages → Audio** : l'entrée sur laquelle arrive le son du SDR (voir chapitre 4).

Envie de jeter d'abord un coup d'œil ? Cliquez sur **Demo** en haut : deux stations simulées font
un contact et vous écoutez. Rien n'est signalé ni consigné. Cliquez à nouveau sur **Demo** pour
revenir. Le Monitor démarre toujours en mode normal.

## 4. Faire entrer l'audio du SDR

Il y a cinq façons. Les deux premières sont les plus simples.

**1. Partager un onglet** (rien à installer). Ouvrez le SDR en ligne dans un onglet du même
navigateur que celui du Monitor. Appuyez sur **Partager l'onglet SDR…**, choisissez cet onglet et
activez *Partager l'audio de l'onglet* dans la fenêtre qui apparaît. Pour arrêter : **Arrêter le
partage**.

**2. Écouter via vos haut-parleurs.** Choisissez comme entrée un appareil suivi de
**[meeluisteren]**, par exemple *Haut-parleurs (Realtek(R) Audio) [meeluisteren]*. Le Monitor entend
alors exactement ce qui sort de cette sortie, quel que soit le programme, et vous entendez toujours
le SDR vous-même. Si le SDR joue dans un casque ou sur une sortie HDMI, choisissez celle-ci. Si cela
reste silencieux, regardez dans le mélangeur de volume de Windows quelle sortie le navigateur
utilise et choisissez la même.

**3. Mixage stéréo.** Si votre carte son le propose, activez-le dans les paramètres son de Windows et
choisissez-le comme entrée. Il capte cependant tout le son du PC.

**4. VB-Cable** (câble audio virtuel gratuit). Dans Windows, réglez la sortie du navigateur sur
*CABLE Input* et choisissez *CABLE Output* dans le Monitor. La méthode la plus propre. Pour entendre
le SDR vous-même, activez dans Windows *Écouter ce périphérique* sur CABLE Input.

**5. Fichier WAV.** Enregistrez le SDR et appuyez sur **Ouvrir un WAV…**. Tout le fichier est analysé
d'un coup, environ trente fois plus vite que la lecture. Presque tout WAV convient : 8, 16, 24 ou
32 bits, virgule flottante, A-law et mu-law, mono ou multicanal, toute fréquence
d'échantillonnage, jusqu'à 200 Mo (plus d'une demi-heure en 48 kHz mono). Avec plusieurs canaux, le Monitor prend celui qui a le plus de signal. MP3, FLAC,
Opus, M4A et Ogg ne fonctionnent *pas* : enregistrez en WAV. Enregistrez toute l'émission, d'avant
la première tonalité à après la dernière ; un demi-burst est rejeté par le contrôle.

Le bloc **Audio du SDR** à gauche montre le niveau. En haut à droite, un voyant indique *signal
présent*, *silence* ou *pas d'audio*. Gardez le niveau sous −18 dB, hors de la partie colorée de
l'indicateur ; s'il y entre, baissez le volume du SDR ou du navigateur.

## 5. Le poste d'écoute : la même fréquence d'accord

C'est de loin la raison la plus fréquente pour laquelle rien n'arrive : **réglez le SDR en ligne
exactement sur la même fréquence d'accord que KOGGE Chat, en USB.** Votre signal apparaît alors dans
le Monitor à la même fréquence audio que dans KOGGE Chat. Si le SDR est décalé de 2 kHz, votre
signal sort de sa fenêtre et le Monitor n'entend rien, même si votre signal est parfaitement clair
sur la bande.

Les fréquences d'accord standard de KOGGE Chat (kHz, USB) :

| Bande | Accord | Bande | Accord |
|---|---|---|---|
| 160 m | 1843,000 | 17 m | 18097,000 |
| 80 m | 3581,000 | 15 m | 21083,000 |
| 60 m | 5359,000 | 12 m | 24917,000 |
| 40 m | 7051,000 | 10 m | 28083,000 |
| 30 m | 10133,000 | 6 m | 50320,000 |
| 20 m | 14083,000 | 2 m | 144180,000 |
| 70 cm | 432070,000 | 23 cm | 1296600,000 |

La barre **Poste d'écoute** sous les bandes :

- **Bande** — choisissez la bande ; la fréquence d'accord passe au standard de KOGGE Chat.
- **locator** et **dial** (fréquence d'accord) — ceux du SDR. Appuyez sur **Appliquer** (ou Entrée). Le Monitor n'entend
  que de l'audio et ne sait pas où le SDR est réglé ; il utilise ces valeurs pour les distances, le
  journal et la carte.
- **★ Garder** — enregistre ce SDR comme favori. Ensuite, vous le choisissez d'un clic dans la liste
  à gauche, et le locator et l'accord sont réglés aussitôt.
- **Ouvrir le SDR** — ouvre le site du SDR (à saisir sous *Réglages → Poste d'écoute*).

Attention : si vous écoutez via un SDR situé par exemple en Andorre, entrez le locator de l'Andorre,
pas le vôtre.

## 6. L'écran

| Partie | Ce que vous voyez |
|---|---|
| Barre du haut | votre poste d'écoute, l'horloge UTC, les boutons **Partager l'onglet SDR…**, **Demo**, **Ouvrir un WAV…**, **Effacer**, **Réglages**, **Mode d'emploi**, commentaires, plein écran et jour/nuit. En dessous : la source audio, les profils recherchés, la langue et le voyant de signal |
| Barre des bandes | les bandes, luminosité et contraste, la palette de couleurs, **Crête**, **2D/3D** et **Effacer** pour la cascade |
| Poste d'écoute | favoris, locator et dial du SDR, **Appliquer**, **★ Garder**, **Ouvrir le SDR** |
| Cascade | le spectre audio de 250 à 2500 Hz, avec la courbe de spectre au-dessus (voir chapitre 7) Faites glisser le bord inférieur pour l'agrandir ou la réduire |
| Audio du SDR | le niveau d'entrée |
| Écoute | les compteurs (voir chapitre 8) |
| Messages lus | chaque message arrivé complet. Avec **◀** devant le titre, vous repliez la colonne de gauche pour gagner de la place ; **▶** la rétablit |
| Bursts captés | chaque émission décodée, la plus récente en haut (voir chapitre 8) |
| En l'air maintenant | les stations que la carte a vues émettre dans la dernière demi-heure, avec bande, fréquence et profil. Un clic règle la bande et le dial du poste d'écoute pour que la station tombe dans la cascade ; réglez ensuite le SDR en ligne à la main sur le dial indiqué |
| Entendus | les stations que le Monitor connaît ; cliquez pour les statistiques |
| Journal d'écoute | chaque station entendue, à enregistrer en CSV ou ADIF (voir chapitre 10) |

**Chercher sur** (en haut) : normalement le Monitor cherche sur les trois profils. Si vous savez
qu'un seul profil est utilisé, choisissez *large seulement*, *moyen seulement* ou *étroit
seulement* ; cela économise du calcul sur un ordinateur lent.

## 7. La cascade

**La couleur, c'est la force** : le bleu est faible, l'orange et le jaune sont forts. Cela vaut aussi
pour les fanions et les listes.

Chaque burst capté reçoit un **fanion** avec l'indicatif et le report (SNR en dB), dans la couleur de
ce report. Un fanion à **bord rouge** est votre propre émission. Plus il est ancien, plus il pâlit ;
après dix minutes il disparaît. En 2D, une bande claire marque la largeur du burst.

- **Luminosité** et **Contraste** — adaptez la cascade au bruit du SDR.
- **Palette de couleurs** — Elfsteden, Spectrum, Feu, Viridis (adaptée au daltonisme) ou Gris.
- **Crête** — garde la valeur la plus haute dans la courbe de spectre, pratique pour retrouver un
  signal faible.
- **Plus haute ou plus basse** — faites glisser le petit trait en bas de la cascade. Un *double-clic*
  dessus rétablit la hauteur normale. Le Monitor retient votre choix.
- **2D / 3D** — la cascade 3D montre le spectre comme un paysage : les signaux forts sont des
  montagnes. *Faites glisser* pour tourner et incliner, *faites défiler* pour zoomer,
  *double-cliquez* pour la vue de départ. **Hauteur** règle la hauteur des montagnes. Le Monitor
  retient votre choix.
- **Effacer** — vide la cascade.

## 8. Ce que signifient les chiffres

**Écoute**

| Compteur | Signification |
|---|---|
| Profils | les profils recherchés (W, M, N) |
| Bursts captés | émissions dont l'en-tête a été décodé |
| En-têtes bons | parmi eux, les en-têtes avec un contrôle correct (CRC). Devrait égaler le nombre de bursts |
| Blocs de données | combien de blocs sont arrivés bons et combien mauvais. Mauvais n'est pas perdu : KOGGE Chat les répète automatiquement |
| Messages complets | messages arrivés en entier |
| Dernier burst | il y a combien de temps le dernier burst est arrivé |
| Candidats rejetés | la recherche réagit aussi au bruit ; le contrôle de l'en-tête l'élimine. Des milliers par quart d'heure, c'est normal et cela ne dit rien de la réception |

**Bursts captés** — par émission :

| Colonne | Signification |
|---|---|
| UTC | heure |
| Mod | profil : W (large), M (moyen) ou N (étroit) |
| Hz | fréquence audio du burst |
| SNR | rapport signal/bruit en dB ; la couleur suit la force |
| Type | CQ, connexion, message, accusé de réception, etc. |
| De / À | indicatifs ; une étoile ★ est votre propre station |
| Niv | le niveau de protection : combien de correction d'erreurs contenait le burst |
| Blocs | blocs de données bons / total |
| Contenu | court résumé du contenu |

Avec **seulement les miennes**, seules vos propres émissions restent. **Effacer** vide la liste ; le
journal d'écoute et les statistiques restent.

## 9. Indicatifs

KOGGE Chat transmet les indicatifs sous forme de clé courte ; l'indicatif complet figure dans le
premier message d'une connexion. Si le Monitor manque ce message, il affiche la clé sous la forme
`#XXXX`. Saisissez l'indicatif sous **Ajouter un indicatif** et appuyez sur **Associer** : désormais
le Monitor le reconnaît.

## 10. Journal d'écoute et statistiques

Chaque station qui passe avec un indicatif lisible entre dans le **journal d'écoute** : une ligne par
station, bande et poste d'écoute toutes les cinq minutes, pour que cela reste un journal et non un
enregistrement. Enregistrez le journal avec **CSV** ou **ADIF**. L'ADIF suit ADIF 3, avec `SWL=Y`
et votre poste d'écoute comme `STATION_CALLSIGN`, pour l'importer dans votre propre logiciel de
trafic.

Cliquez sur **Statistiques** sous **Entendus** (ou sur une station) pour un aperçu par station :
nombre de bursts, meilleur SNR et SNR moyen, bandes, profils, la plus grande distance jusqu'à votre
poste d'écoute, et quand la station a été entendue pour la première et la dernière fois.
**Remise à zéro** recommence les statistiques.

Les stations de démonstration et ce qui vient d'un fichier WAV ne sont ni consignés ni comptés.

## 11. Sur la carte : KOGGE Spot

Sous *Réglages → Poste d'écoute*, activez **Signaler à KOGGE Spot ce que ce récepteur entend**.
Chaque station qui passe avec un indicatif lisible est alors signalée à la carte des stations sur
https://koggemode.org/spot/. Une ligne y apparaît de l'émetteur à votre poste d'écoute. C'est
particulièrement utile avec un SDR lointain : vous voyez des trajets sans que quelqu'un d'autre
doive être en l'air avec KOGGE.

Pour cela, le locator et la fréquence d'accord du SDR doivent être justes ; sinon le signalement
arrive au mauvais endroit ou sur la mauvaise fréquence. Avec **Envoyer un signalement d'essai**,
vous vérifiez que les signalements arrivent. L'adresse du serveur de signalement et une éventuelle
clé n'ont normalement pas à être modifiées.

## 12. Réglages

| Onglet | Quoi |
|---|---|
| Poste d'écoute | qui écoute, signalement sur la carte, locator, fréquence d'accord et site du SDR, le serveur de signalement |
| Audio | l'entrée, avec l'explication des cinq façons |
| Divers | langue, le **suppresseur de parasites**, et si le Monitor prévient qu'une nouvelle version est prête |

Le **suppresseur de parasites** efface les impulsions brèves et fortes (orages, alimentations à
découpage) avant le décodage. Avec un signal propre, il change peu de chose ; sur une bande chargée,
parfois beaucoup. Il est activé par défaut.

**Nouvelle version.** Une fois par jour, le Monitor récupère un petit fichier sur koggemode.org pour
voir s'il existe une version plus récente. Rien n'est envoyé. Si une version est prête, une barre
apparaît en haut à droite avec **Télécharger** et **Plus tard**. S'il y a des nouvelles sur le site,
le bouton **Actualités** devient orange.

## 13. Quand rien n'arrive

1. **Le SDR est-il sur la même fréquence d'accord que KOGGE Chat, en USB ?** C'est la cause neuf
   fois sur dix (voir chapitre 5).
2. **L'indicateur de niveau bouge-t-il ?** Sinon, aucun audio n'arrive : choisissez une autre entrée
   ou partagez de nouveau l'onglet (chapitre 4).
3. **Vous voyez votre signal dans la cascade, mais pas de burst ?** Le signal est alors trop faible au
   SDR, ou hors de la bande passante du SDR (généralement 0 à 3 kHz audio). Essayez un SDR plus
   proche, ou le profil étroit.
4. ***Chercher sur* est-il réglé sur un seul profil ?** Réglez-le sur *tous les profils*.
5. **Un fichier WAV ne donne rien ?** Enregistrez toute l'émission, en WAV (pas en MP3).

## 14. Fichiers

| Quoi | Où |
|---|---|
| Réglages | `%APPDATA%\KOGGEMonitor\config.json` |
| Statistiques | `%APPDATA%\KOGGEMonitor\statistiek.json` |
| Fichier journal du programme | `%APPDATA%\KOGGEMonitor\kogge.log` |
| Journal d'écoute | `Documents\KOGGE Monitor\swl-logboek.jsonl` |

Collez simplement un chemin avec `%APPDATA%` dans la barre d'adresse de l'Explorateur.

**Si le programme se bloque.** Un chien de garde veille. Si le cœur ne répond plus pendant plus de
six secondes, une barre rouge apparaît en haut (*Pas de connexion avec le programme*) et le Monitor
note dans `kogge.log` exactement où il en était. Joignez ce fichier quand vous le signalez. Si la
barre rouge reste mais que les chiffres continuent après **Ctrl+R**, le problème venait de la
fenêtre et non du programme.

## 15. Commentaires et aide

Un problème, ou une idée ? Cliquez en haut sur l'**icône de commentaires** (la bulle) : elle ouvre le
formulaire de commentaires sur koggemode.org. Indiquez la version (en bas de l'écran), le SDR
utilisé et ce qui s'est passé.

- Site : https://koggemode.org
- Code source : https://github.com/PD3RAH/kogge-monitor
- Groupe Facebook : https://www.facebook.com/groups/koggechat/

KOGGE Monitor est un logiciel libre sous licence MIT, sans aucune garantie. La description technique
du mode se trouve dans `SPEC.md` dans le dossier d'installation.
