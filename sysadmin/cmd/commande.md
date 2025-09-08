## fysystem

## standart
* System de fichiers = Filesystem
* Filesystem Hierarchy Standard (FHS): Standard Linux (version 3 datant de 2025)
* composé de fichiers et de répertoires
* sur linux tout n'est que fichiers
* repose sur le disque & format (formater)

## list
```shell
ls -larth ${directory}
ls -1 ${directory} ## afiche just en list sans reperetoir cache
```

## change directory
```shell
cd ${directory}
cd / | .. | .

pwd

## install tree
sudo apt update
sudo apt install tree
tree
```
---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* le chargeur d'amorçage (vue dans la vidéo sur le boot)

```shell
/boot/
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* les binaires de base & réservés aux administrateurs

```shell
/bin/
/sbin/
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* les périphériques physiques ou virtuelles
		* le stockage (hdd, ssd, cd, usb...)
		* les terminaux (tty - cf vidéos précédentes)
		* /dev/null, /dev/zero ou /dev/random
		* ...

```shell
/dev/
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* les fichiers de configuration

```shell
/etc/
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* les home dédiées aux utilisateurs (vrais ou applicatifs)

```shell
/home/
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* les librairies utilisées par les binaires ou applicatifs

```shell
/lib/
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* les applis optionnelles (installées manuellement)

```shell
/opt/
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* la home de l'utilisateur root

```shell
/root/
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* autres répertoires de binaires non nécessaires au système
		* Unix Système Resources

```shell
/usr/
/usr/bin/
/usr/lib/
/usr/share/
/usr/src/ > code source du noyau (non compilé)
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* fichiers variables = données
		* logs
		* base de données
		* journaux...

```shell
/var/
/var/log/
/var/lib/
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* les fichiers temporaires (vidage)

```shell
/tmp/
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* les pseudos filesystèmes & informations du noyau

```shell
/proc/
/sys/
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* fichiers de récupérations pour le filesystem

```shell
lost+found
```

---------------------------------------------------------------------

# LINUX : Commandes & Hiérarchie du Système de Fichiers

<br>

* les montage temporaires

```shell
/mnt/
/media/
``
