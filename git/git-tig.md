Bien sûr 😄 ! Voici une présentation complète de **Tig**, l’outil interactif de visualisation Git en console, avec les commandes principales et exemples.

---

# **Tig – Présentation**

## 🌟 Qu’est-ce que Tig ?

* Tig est un **interface en console pour Git**
* Permet de **visualiser l’historique des commits**, les branches, les tags et les diff de façon interactive
* **Complément à Git**, pas un remplacement
* Très utile pour **explorer un dépôt rapidement** sans taper plusieurs commandes Git complexes

💡 **Avantages :**

* Visualisation graphique (ASCII) de l’historique
* Navigation facile entre commits, fichiers, branches
* Voir les changements d’un commit ou d’un fichier directement

---

## 🔹 Commandes principales de Tig

| Commande              | Description                                                 |
| --------------------- | ----------------------------------------------------------- |
| `tig`                 | Lance Tig en mode historique global                         |
| `tig <fichier>`       | Affiche l’historique des commits pour un fichier spécifique |
| `tig status`          | Interface interactive du `git status`                       |
| `tig blame <fichier>` | Affiche ligne par ligne qui a modifié quoi (`git blame`)    |
| `tig log`             | Affiche l’historique complet (équivalent `git log`)         |
| `tig stash`           | Visualise et gère le stash                                  |
| `q`                   | Quitter Tig                                                 |
| `Enter`               | Voir le détail d’un commit sélectionné                      |
| `j` / `k`             | Déplacer le curseur vers le bas / haut                      |
| `h`                   | Affiche l’aide des touches                                  |
| `l`                   | Log détaillé pour un commit                                 |
| `C`                   | Voir le diff du commit sélectionné                          |

---

## 🔹 Navigation rapide dans Tig

* **Touches directionnelles** ou `j`/`k` : déplacer le curseur
* **Enter** : ouvrir le détail d’un commit
* **Tab** : basculer entre panels (commit list / diff / files)
* **q** : quitter ou revenir en arrière
* **/ ou n** : rechercher un mot ou un hash de commit

---

## 🔹 Exemple pratique

```bash
# Lancer Tig dans le dépôt
tig

# Visualiser l’historique pour un fichier
tig README.md

# Voir le status
tig status

# Blame d’un fichier
tig blame main.py
```

* Après `tig`, tu peux naviguer avec `j/k`, sélectionner un commit avec `Enter` pour voir le diff complet
* Les merges, branches et tags sont visibles dans l’interface principale

---

## 🔹 Astuces

1. `tig` est excellent pour **voir le graphe des branches** (`git log --graph`) de façon interactive
2. `tig blame` permet de comprendre **qui a modifié quelle ligne**
3. Tu peux **configurer les touches et couleurs** via `~/.tigrc`
4. Combine Tig avec Git Flow pour **visualiser le flux des features et merges**

---

