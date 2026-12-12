Parfait 😄 On va détailler **les branches en Git** de manière claire, avec exemples et bonnes pratiques.

---

## 🌿 Qu’est-ce qu’une branche ?

Une **branche** en Git est un **pointeur vers un commit spécifique**.

* Par défaut, ton dépôt commence avec la branche `main` (ou `master`).
* Créer une branche, c’est créer un **nouveau chemin de développement indépendant** du reste du projet.
* Chaque branche a son **historique de commits**.

💡 **Analogie :** imagine ton projet comme un arbre :

* `main` = tronc principal
* `feature/login` = nouvelle branche = une branche qui part du tronc pour développer une fonctionnalité.

---

## 🧭 Pourquoi utiliser des branches ?

* Travailler sur **une fonctionnalité** sans toucher à la branche principale.
* Tester du code ou corriger un bug sans impacter `main`.
* Faciliter la collaboration : chaque développeur peut travailler sur sa propre branche.

---

## 🛠️ Commandes principales pour les branches

| Commande                  | Description                                   |
| ------------------------- | --------------------------------------------- |
| `git branch`              | Liste toutes les branches locales             |
| `git branch <nom>`        | Crée une nouvelle branche                     |
| `git checkout <nom>`      | Change de branche                             |
| `git switch <nom>`        | Alternative moderne pour changer de branche   |
| `git checkout -b <nom>`   | Crée et bascule sur une nouvelle branche      |
| `git merge <branche>`     | Fusionne une branche dans la branche courante |
| `git branch -d <branche>` | Supprime une branche locale                   |

---

## 🔹 Exemple concret

```bash
# Je suis sur main
git checkout main

# Créer une branche pour une nouvelle fonctionnalité
git checkout -b feature/login

# Je fais mes commits sur feature/login
git add .
git commit -m "Ajout de l'écran de login"

# Revenir sur main et fusionner la branche
git checkout main
git merge feature/login

# Supprimer la branche maintenant qu'elle est fusionnée
git branch -d feature/login
```

---

## 🔹 Représentation visuelle

```
main
  |
  o---o---o---o
       \
feature/login
        o---o
```

* `o` = commits
* `feature/login` = branche qui diverge de `main`
* Après merge, les commits de `feature/login` peuvent être intégrés dans `main`.

---

## 💡 Bonnes pratiques

1. Chaque fonctionnalité ou correction = **sa propre branche**.
2. Nommer les branches clairement : `feature/`, `bugfix/`, `hotfix/`.
3. Faire des merges régulièrement pour éviter des conflits trop complexes.
4. Supprimer les branches fusionnées pour garder le dépôt propre.

---

## default branch

En Git, une **branch “default”** (ou branche par défaut) est **la branche principale sur laquelle le dépôt démarre et vers laquelle les nouveaux clones pointent**.

Voici l’explication détaillée :

---

## 🌿 Définition

* La **branch par défaut** est celle qui est créée automatiquement lors de l’initialisation d’un dépôt.
* Sur cette branche, tu retrouves le **dernier état stable** du projet.
* Quand quelqu’un clone ton dépôt, Git pointe automatiquement sur cette branche.

💡 Par défaut, Git crée la branche **`main`** (auparavant `master` dans les versions plus anciennes).

---

## 🔹 Exemple

```bash
git init
git status
# HEAD pointe sur la branche 'main' par défaut
```

* Si tu clones un dépôt distant :

```bash
git clone https://github.com/utilisateur/projet.git
cd projet
git branch
# * main  ← branche par défaut
```

* Tous les commits initiaux et merges se font souvent sur cette branche jusqu’à ce que d’autres branches soient créées.

---

## 🔹 Rôle de la branche par défaut

1. **Référence centrale** : pour les merges, pull requests, et releases.
2. **Point de départ** : pour créer des branches de fonctionnalités (`feature/xyz`) ou de correction (`bugfix/xyz`).
3. **Historique principal** : souvent utilisé pour la production ou la version stable du projet.

---

## 💡 Astuce

* Tu peux changer la branche par défaut sur GitHub, GitLab ou dans un dépôt local :

```bash
git branch -M main
```

ou sur GitHub via les **Settings → Branches → Default branch**.

* Même si tu crées des branches alternatives, la **default** reste celle que Git considère comme principale pour le dépôt.

---

