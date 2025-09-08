# SSH 

<br>

* SSH = Secure Shell
* Avant ? telnet ou rsh (remote shell)
* sécurité des communications entre 2 machines
    * cryptographie
    * et un système de clefs public/privée
* port par défaut = 22
* on parle aussi tunnel SSH

<br>

* fonctionnement client > server

-----------------------------------------------------------------

# Chiffrement symétrique


<br>

* clef commune à celui qui émet le message et celui qui le lit

* les deux protagonistes doivent avoir la même clef

<br>

* avantage principal : très rapide à déchiffrer

<br>

* inconvénient principal : pas assez sécurisé si la clef compromise


<br>

# Chiffrement asymétrique


<br>

* chaque individu possède une paire de clef :
    * clef publique : transmis aux autres personnes
    * clef privée : qu'il conserve et sécurise

<br>

* attention :
    * un message chiffré par une clef publique
    * uniquement décrypté par la clef privée qui correspond
    * calculs complexes

<br>

* avantage principal : méthode très sécurisée

<br>

* inconvénient principal : message long à déchiffrer

----------------------------------------------------------------------

# Et pour SSH ?


<br>

* besoin d'un système performant : sécurisé et rapide
    * mixte des deux méthodes

<br>

Communication SSH :

<br>

0. Client > Serveur : TCP - initie la connexion - poignée de main (handshake) SYNchronize

<br>

1. Serveur > Client : TCP - réponse handshake SYN/ACKnowledge

<br>

2. Client > Serveur : TCP - confirmation handshake ACK

<br>

3. Client > Serveur : SSH - Version serveur

<br>

4. Serveur > Client : SSH - Version client

<br>

...init key

<br>

5. Client > Serveur : SSH - requête Diffie Hellman (objectif définir clef symétrique)

<br>

6. Serveur > Client : SSH - envoi de la clef symétrique chiffré par la clef publique asymétrique

<br>

7. Client > Serveur : SSH - début des échanges par le chiffrement de la clef symétrique


----------------------------------------------------------------------


# SSH : installation client & server



<br>

* pour le client :

```shell
sudo apt install openssh-client
```

<br>

* pour le serveur :

```shell
sudo apt install openssh-server

man sshd_config

cat /etc/ssh/sshd_config
```
----------------------------------------------------------------------


# SSH : Installation & Configuration côté serveur


<br>

Principaux paramètres :
<br>

		* AcceptEnv : fixer les variables d'env pouvant être importées via le client
<br>

		* AllowAgentForwarding : permet de conserver votre clef (ex : rebond)
<br>

		* AllowGroups / DenyGroups : limiter les groupes à se connecter via ssh
<br>

		* AllowUsers / DenyUsers : limiter les users
<br>

		* Banner : ajouter une bannière à la connexion ssh
<br>

		* Password : mettre les deux à no pour disable password
				* ChallengeResponseAuthentication - RFC 4256 > poser des questions à l'utilisateurs (password..) > plus sécurisé
				* PasswordAuthentication - RFC 4252 > specific au password
<br>

		* ChrootDirectory : spécifier au chroot pour users/groups (utilisé avec match généralement)
<br>

		* Ciphers : combinaison des algorithmes d'échange
<br>

		* ClientAliveCountMax : le nombre connexion sans réponse avant cloture de la connexion
<br>

		* ClientAliveInterval : durée de la connexion ssh sans activité (envoi une requête si sans réponse = déconnexion)
<br>

		* Compression : defaut yes
<br>

		* DisableForwarding : supprime les fowarding agent, x11...
<br>

		* ExposeAuthInfo : permet d'afficher des informations l'authentification (path du fichier dans SSH_USER_AUTH)
<br>

		* FingerprintHash : type de hash pou rle fingerprint
<br>

		* ForceCommand : commande exécutée à la connexion (bypass les commandes clientes)
<br>

		* GatewayPorts : désactivation du port forwarding possible (no)
<br>

		* HostbasedAcceptedKeyTypes : type de clefs accepté : edcsa, rsa...

----------------------------------------------------------------------------

# SSH : Installation & Configuration côté serveur


<br>

		* HostbasedAuthentication : authentification sur la clef par host (pas par user)
<br>

		* HostKey / HostCertificate : localisation des fichiers de clefs ou certificatss
<br>

		* IPQoS : limitation de service via débit et/ou délai
<br>

		* Kerberos Authentication : activation de l'authentification via kerberos
<br>

		* ListenAddress : interface/ip d'écoute
<br>

		* LoginGraceTime : délai pour s'authentifier (120 secondes par défaut)
<br>

		* LogLevel : niveau de logs
<br>

		* Match : permet de conditionner une liste d'acions sous condition
<br>

		* MaxSessions : connexions permisses par connexion réseau
<br>

		* PermitEmptyPasswords : permettre un password vide
<br>

		* PermitOpen : quel port forwarding est autorisé
<br>

		* PermitRootLogin : autorisé la connexion en tant que root via ssh (défaut prohibit-password)
<br>

		* PermitUserRC : permettre l'utilisation d'un ssh rc (~/.ssh/rc) = similaire à profile
<br>

		* Port : spécifier le port d'écoute du serveur ssh
<br>

		* PrintLastLog : spécifie la denrière connexion réalisé sur le serveur à la connexion suivante
<br>

		* PrintMotd : affichage d'un message d'accueil (similaire à banner)
<br>

		* PubkeyAcceptedKeyTypes : type de clefs publiques autorisées
<br>

		* PubkeyAuthentication : autoriser ou non l'authentification par clef
<br>

		* StrictModes : vérifie les fichiers et directories avant d'accepter la connexion
<br>

		* SyslogFacility : format des logs
<br>

		* UsePAM (Pluggable Authentication Module) : utilisation du module PAM
<br>

		* X11Forwarding : authoriser le forward x11 (serveur graphique)

----------------------------------------------------------------------------

# SSH : Installation & Configuration côté serveur


<br>

* filtre par match (adduser xavki):

```
Match User xavki
Banner /etc/banner.txt
X11Forwarding no
Match All
```

Ex : modification password (erreur)

<br>

* prise en compte des modifications

```
sudo service sshd restart
```

Rq : ssh maintient les connexions existantes

----------------------------------------------------------------------------


# SSH - Génération et Utilisation de la clef



<br>

* principe clefs
  * clef privée
  * clef privée
  * type de clef / algorithme (rsa, dsa, ecdsa)
  * longeur de clef (dépend de l'algo ecdsa 521)

<br>

* génération via ssh-keygen

```shell
ssh-keygen -t ecdsa -b 521
```

<br>

* spécifier la localisation de sortie

```shell
ssh-keygen -t ecdsa -b 521 -f /myhome/.ssh/maclefprivee
```

<br>

* ssh-keygen fourni un prompt pour vous aider

<br>

* important : ajout d'une passphrase
  * sinon une clef ssh est plus dangereuse qu'un password

<br>

* permissions sur les fichiers de clefs < 0600

--------------------------------------------------------------------------------------

# SSH - Génération et Utilisation de la clef


<br>

* ajout de votre clef publique sur le host distant

```shell
vim /home/user/.ssh/authorized_keys
```

Remarque : specific pour une ip

```shell
from="10.0.0.?,*.example.com",no-X11-forwarding ssh-rsa AB3Nz...EN8w== xavki@monhost
```

<br>

* utilisation de la clef

```shell
ssh -i /localisation/clef/privee xavki@monhost
```

---------------------------------------------------------------------------

# SSH - Agent SSH


<br>

Objectifs :
* éviter de resaisir le password
* embarquer sa clef avec soi et ne pas la perdre en cas de rebond
* pour tout ce qui est à base de ssh : scp, sftp avec ssh...

<br>

* utilisation de la clef

```shell
ssh -i /localisation/clef/privee xavki@monhost
```

ou plus facilement par un agent ssh (embarque votre configuration ssh)

<br>

* check si un agent tourne

```shell
ps -p $SSH_AGENT_PID
```

<br>

* lancement d'un agent ssh

```shell
eval `ssh-agent`
```

---------------------------------------------------------------------------

# SSH - Agent SSH


<br>

* ajout de la clef à l'agent (par défaut)

```shell
ssh-add
```

<br>

* ajout de plusieurs clef

```shell
ssh-add ~/.ssh/titi
ssh-add ~/.ssh/toto
```


<br>

* check de la clef de l'agent

```shell
ssh-add -l
```

---------------------------------------------------------------------------

# SSH - Agent SSH


<br>

* supprimer une clef de son agent

```shell
ssh-add -d ~/.ssh/titi
```

ou toutes les clefs

```shell
ssh-add -D
```

<br>

* clef de vérouillage de l'agent

```shell
ssh-add -x
```

* pour déverouiller toutes les clefs de l'agent

```shell
ssh-add -X
```

<br>

* durée d'une vie seconde d'une clef embarquée par l'agent

```shell
ssh-add -t 120 ~/.ssh/titi
```

--------------------------------------------------------------------------

# SSH - ssh config


<br>

Objectifs :
- configurer ses connexions ssh
- en fonction des hosts (pattern possible)
- définition d'éléments standards : user, port, clef
- d'autres éléments : forward agent, forward X...
- proxy et jump
- toutes les options de ssh

* attention : se lit de haut en bas


<br>

* redéfinir le nom cible pour ssh

```
Host toto
  HostName 172.17.0.2
```

--------------------------------------------------------------------------

# SSH - ssh config


<br>

* définir le user à utiliser

```
Host toto
  HostName 172.17.0.2
  User oki
```

<br>

* le port et la clef à utiliser

```
Host toto
  HostName 172.17.0.2
  User oki
  Port 22
  IdentityFile ~/.ssh/id_rsa
```

--------------------------------------------------------------------------

# SSH - ssh config


<br>

* multiplexer sa connexion (réutilisation de connexion tcp)

```
Host *
  User oki
  Port 22
  IdentityFile ~/.ssh/id_rsa
  ControlPath ~/.ssh/controlmasters/%r@%h:%p
  ControlMaster auto
  ControlPersist 600
  PreferredAuthentication publickey
  AddressFamily inet
  Protocol 2
  Compression yes
```

<br>

* forwarding

```
Host toto
  HostName 172.17.0.2
  User oki
  Port 22
  IdentityFile ~/.ssh/id_rsa
  ForwardAgent yes
  ForwardX11 yes
  ForwardX11Trusted yes
```
