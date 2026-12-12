Excellente question 👍 — comprendre les **types de commits** est essentiel pour garder un historique Git **propre, lisible et professionnel**, surtout en équipe (et avec des outils comme **Git Flow** ou **Tig**).

Voici une présentation complète 👇

---

# 🌿 **Les différents types de commits Git**

## 🔹 1️⃣ Le commit : c’est quoi ?

Un **commit** est une *photo instantanée* (snapshot) du projet à un moment donné.
Chaque commit doit avoir :

* **Un message clair**
* **Une seule idée ou modification cohérente**
* **Un auteur et une date**

👉 Les commits forment une **chronologie du projet**, utile pour revenir en arrière, comprendre l’évolution et gérer les merges.

---

## 🔹 2️⃣ Typologie classique (Git Conventionnelle)

La communauté (notamment Angular, puis *Conventional Commits*) a introduit une **convention de nommage standardisée**, très utilisée dans les CI/CD, changelogs et outils d’analyse.

### 🔸 Syntaxe :

```
<type>(scope): <message court>
```

### 🔸 Exemple :

```
feat(auth): ajout du login avec JWT
fix(ui): corrige le bug du bouton de déconnexion
docs(readme): ajoute la section installation
```

---

## 🔹 3️⃣ Les types de commits les plus courants

| Type         | Signification                                   | Exemple                                            |
| ------------ | ----------------------------------------------- | -------------------------------------------------- |
| **feat**     | Nouvelle fonctionnalité                         | `feat(api): ajoute endpoint /users`                |
| **fix**      | Correction de bug                               | `fix(db): corrige la connexion PostgreSQL`         |
| **docs**     | Documentation uniquement                        | `docs: complète le README`                         |
| **style**    | Formatage, indentation, renommage               | `style: reformate le code Go selon gofmt`          |
| **refactor** | Refactorisation sans changement de comportement | `refactor: simplifie la logique de validation`     |
| **perf**     | Amélioration de performance                     | `perf(api): réduit le temps de réponse`            |
| **test**     | Ajout ou modification de tests                  | `test(repo): ajoute les tests unitaires`           |
| **chore**    | Tâches diverses (build, dépendances, CI/CD)     | `chore(ci): met à jour le workflow GitHub Actions` |
| **build**    | Changements sur le système de build             | `build(docker): optimise la taille de l’image`     |
| **ci**       | Changements de pipeline CI/CD                   | `ci: corrige la config de la pipeline`             |
| **revert**   | Annule un commit précédent                      | `revert: revert du commit 1a2b3c4`                 |

---

## 🔹 4️⃣ Exemple concret d’historique lisible

```
* feat(auth): ajout du login JWT
* fix(ui): corrige le bouton "Logout"
* docs: ajoute la documentation d’installation
* refactor(core): simplifie la fonction de parsing
* test(api): ajoute les tests du endpoint /users
* chore: met à jour les dépendances
```

➡️ En un coup d’œil, tu sais ce qui a été fait, sans lire tout le diff.

---

## 🔹 5️⃣ Bonus : Commit conventionnel et versioning automatique

Avec ces conventions :

* Les outils comme **semantic-release** ou **standard-version** peuvent générer automatiquement :

  * les **changlogs**
  * les **versions (MAJOR.MINOR.PATCH)** selon le type de commit (`feat` = minor, `fix` = patch)
  * les **tags Git** correspondants

---

## 🔹 6️⃣ Bonnes pratiques

✅ Un commit = une idée claire
✅ Message à l’impératif (ex : *“ajoute la fonction”*, pas *“ajouté la fonction”*)
✅ Pas de gros commits “fourre-tout”
✅ Toujours tester avant de commit
✅ Utiliser `git commit -s` ou `-m` avec des messages explicites

---

Bien sûr 👍 Voici un récapitulatif clair et complet des **différentes commandes Git autour de `git commit`**, selon les usages les plus courants :

---

## 🧱 Commandes de base

### 1. **Créer un commit simple**

```bash
git commit -m "message du commit"
```

Crée un commit avec le message spécifié.

---

### 2. **Ajouter et committer directement**

```bash
git commit -am "message du commit"
```

Fait deux choses :

* `-a` ajoute **tous les fichiers déjà suivis** (modifiés ou supprimés)
* `-m` définit le message du commit
  ⚠️ Ne prend **pas** en compte les fichiers **non suivis** (`untracked`).

---

### 3. **Commit interactif (choix des modifications)**

```bash
git commit -p
```

Permet de **sélectionner les changements ligne par ligne** à inclure dans le commit.

---

### 4. **Commit avec un éditeur**

```bash
git commit
```

Ouvre ton éditeur Git par défaut (souvent Vim, Nano ou VSCode) pour écrire le message.

---

## 🧩 Commandes avancées

### 5. **Amender le dernier commit**

```bash
git commit --amend
```

Ouvre l’éditeur pour modifier le **message** ou le **contenu** du dernier commit.
Si tu veux juste changer le message :

```bash
git commit --amend -m "nouveau message"
```

> ⚠️ Ne fais pas ça sur un commit déjà poussé (risque de conflit).

---

### 6. **Commit sans vérifier les hooks (ex: pre-commit)**

```bash
git commit --no-verify -m "message"
```

Ignore les hooks Git (utile pour bypass un linter ou test temporairement).

---

### 7. **Commit avec une date spécifique**

```bash
git commit --date="2025-11-03 14:30:00" -m "Commit rétrodaté"
```

Définit une date personnalisée pour le commit.

---

### 8. **Commit en signant (GPG / SSH)**

```bash
git commit -S -m "message signé"
```

Signe ton commit cryptographiquement (utile pour la vérification d’auteur).

---

### 9. **Commit depuis un template de message**

```bash
git commit -t chemin/vers/template.txt
```

Utilise un fichier comme modèle pour le message (souvent dans `.gitmessage.txt`).

---

### 10. **Commit en gardant le message précédent**

```bash
git commit --reuse-message=HEAD
```

Répète le message du dernier commit.
Ou :

```bash
git commit --reedit-message=HEAD
```

Répète mais ouvre l’éditeur pour le modifier.

---

## 💡 Bonus : Workflow typiques

| Action                       | Commande                                                 |
| ---------------------------- | -------------------------------------------------------- |
| Commit rapide                | `git commit -am "fix: bug login"`                        |
| Modifier le dernier commit   | `git add . && git commit --amend --no-edit`              |
| Commit avec un message édité | `git commit --amend -m "refactor: update auth flow"`     |
| Commit partiel (sélectif)    | `git add -p && git commit -m "feat: only changed lines"` |
| Commit signé                 | `git commit -S -m "chore: release 1.2.0"`                |

---

Excellente question 👌
Voici un guide **complet et structuré** sur les **commandes Git pour manipuler des commits** — que ce soit pour les **modifier, réorganiser, fusionner, supprimer ou restaurer**.

---

## 🧱 1. Visualiser les commits

### Afficher l’historique simple

```bash
git log
```

### Historique condensé (1 ligne par commit)

```bash
git log --oneline
```

### Historique graphique

```bash
git log --oneline --graph --decorate --all
```

> Idéal pour visualiser les branches et merges.

---

## ✏️ 2. Modifier des commits

### Modifier le dernier commit (contenu ou message)

```bash
git commit --amend
```

### Modifier un commit plus ancien (interactif)

```bash
git rebase -i HEAD~3
```

➡️ Ouvre un éditeur avec les 3 derniers commits.
Tu peux :

* `pick` — garder tel quel
* `reword` — modifier le message
* `edit` — modifier le contenu
* `squash` — fusionner avec le précédent
* `drop` — supprimer

Exemple :

```
pick 12ab3c4 ajout API
reword 56de7f8 correction bug
squash 9f10a11 nettoyage
```

---

## 🧩 3. Réorganiser ou fusionner des commits

### Rebase interactif pour réordonner ou fusionner

```bash
git rebase -i HEAD~5
```

➡️ Permet de :

* Changer l’ordre des commits
* Fusionner plusieurs commits (`squash` ou `fixup`)
* Nettoyer ton historique avant un merge

---

### Fusionner plusieurs commits en un seul

```bash
git reset --soft HEAD~3
git commit -m "feat: fusion des 3 commits précédents"
```

> Garde les changements en staging et crée un nouveau commit regroupé.

---

## 🗑️ 4. Supprimer ou annuler des commits

### Supprimer les derniers commits (sans perdre les modifs)

```bash
git reset --soft HEAD~2
```

➡️ Supprime 2 commits, mais garde les fichiers modifiés **staged**.

### Supprimer les commits et les modifications

```bash
git reset --hard HEAD~2
```

➡️ ⚠️ Tout est perdu (sauf si tu as un backup ou que tu les as poussés).

### Annuler un commit déjà poussé (de manière propre)

```bash
git revert <commit_hash>
```

➡️ Crée un nouveau commit qui **inverse** celui spécifié.

---

## 🔄 5. Déplacer ou réappliquer des commits

### Changer la base d’une branche (rebase sur une autre)

```bash
git rebase main
```

➡️ Rejoue tes commits au-dessus de `main`.

### Appliquer un commit spécifique ailleurs (cherry-pick)

```bash
git cherry-pick <commit_hash>
```

➡️ Copie un commit dans ta branche courante.

### Appliquer plusieurs commits

```bash
git cherry-pick <hash1>..<hash2>
```

➡️ Applique une plage de commits.

---

## 🧰 6. Nettoyage et inspection

### Voir les différences entre commits

```bash
git diff HEAD~1
```

➡️ Montre ce qui a changé depuis le commit précédent.

### Supprimer un commit du milieu de l’historique

```bash
git rebase -i HEAD~n
```

➡️ Supprime simplement la ligne du commit (`drop`).

---

## ⚙️ 7. Réparer des erreurs

### Si tu as reset par erreur :

```bash
git reflog
```

➡️ Affiche **toutes les positions précédentes** de HEAD (même supprimées).
Puis :

```bash
git reset --hard <ancien_hash>
```

➡️ Restaure ton repo à un état antérieur.

---

## 💡 Bonus : raccourcis pratiques

| Action                                             | Commande                                                |
| -------------------------------------------------- | ------------------------------------------------------- |
| Modifier le dernier commit sans changer le message | `git commit --amend --no-edit`                          |
| Annuler le dernier commit, garder les fichiers     | `git reset --soft HEAD~1`                               |
| Supprimer complètement le dernier commit           | `git reset --hard HEAD~1`                               |
| Fusionner N commits en un seul                     | `git reset --soft HEAD~N && git commit`                 |
| Revenir à un commit précis                         | `git checkout <hash>` (ou `git switch --detach <hash>`) |

---

Parfait 💪 Voici une **cheat sheet Git – Manipulation des commits** en **Markdown**, bien structurée et lisible.
Tu peux la copier dans ton dépôt sous le nom `GIT-COMMITS.md` par exemple.

---

````markdown
# 🧠 Git Cheat Sheet – Manipulation des Commits

## 🧱 1. Visualiser les commits

```bash
# Historique détaillé
git log

# Historique condensé (1 ligne par commit)
git log --oneline

# Historique graphique (branches, merges)
git log --oneline --graph --decorate --all
````

---

## ✏️ 2. Modifier des commits

```bash
# Modifier le dernier commit (contenu ou message)
git commit --amend

# Modifier seulement le message du dernier commit
git commit --amend -m "nouveau message"

# Modifier un commit plus ancien (rebase interactif)
git rebase -i HEAD~3
# Actions possibles :
# pick   = garder
# reword = changer le message
# edit   = modifier le contenu
# squash = fusionner avec le précédent
# drop   = supprimer
```

---

## 🧩 3. Réorganiser ou fusionner des commits

```bash
# Rebase interactif (changer l’ordre, fusionner, supprimer)
git rebase -i HEAD~5

# Fusionner les 3 derniers commits en un seul
git reset --soft HEAD~3
git commit -m "feat: fusion des 3 commits précédents"
```

---

## 🗑️ 4. Supprimer ou annuler des commits

```bash
# Supprimer les 2 derniers commits, garder les modifs
git reset --soft HEAD~2

# Supprimer les 2 derniers commits et les modifs
git reset --hard HEAD~2

# Annuler un commit spécifique (revert propre)
git revert <commit_hash>
```

---

## 🔄 5. Déplacer ou réappliquer des commits

```bash
# Rejouer tes commits au-dessus d’une autre branche
git rebase main

# Copier un commit spécifique sur ta branche courante
git cherry-pick <commit_hash>

# Appliquer une plage de commits
git cherry-pick <hash1>..<hash2>
```

---

## 🧰 6. Inspection et nettoyage

```bash
# Voir les différences entre commits
git diff HEAD~1

# Supprimer un commit du milieu de l’historique
git rebase -i HEAD~n
# (Supprime la ligne ou marque 'drop')

# Voir l’historique complet de HEAD (même supprimé)
git reflog
# Restaurer un état précédent
git reset --hard <ancien_hash>
```

---

## 💡 7. Raccourcis utiles

| Action                                             | Commande                                              |
| -------------------------------------------------- | ----------------------------------------------------- |
| Modifier le dernier commit sans changer le message | `git commit --amend --no-edit`                        |
| Annuler le dernier commit, garder les fichiers     | `git reset --soft HEAD~1`                             |
| Supprimer complètement le dernier commit           | `git reset --hard HEAD~1`                             |
| Fusionner N commits en un seul                     | `git reset --soft HEAD~N && git commit`               |
| Revenir à un commit précis                         | `git checkout <hash>` ou `git switch --detach <hash>` |
| Revenir à un commit précédent sans le supprimer    | `git revert <hash>`                                   |

---

## ⚙️ 8. Bonnes pratiques

* 🔒 **Ne modifie pas** des commits déjà poussés sur une branche partagée.
* 🧼 Utilise `rebase -i` avant un merge pour garder un historique clair.
* 📝 Soigne tes messages de commit : `feat:`, `fix:`, `chore:`, `docs:`...
* 💾 Sauvegarde toujours (`git branch backup`) avant un rebase ou reset risqué.

---

Très bonne question 👌
La différence entre un **commit normal** et un **commit de merge** (ou “merge commit”) est fondamentale pour comprendre comment Git gère l’historique et les branches.

---

## 🔹 1. Le commit "classique"

### ✅ Définition :

Un **commit normal** enregistre un **ensemble de modifications** (ajouts, suppressions, éditions) **dans une seule branche**.
Il a **un seul parent** dans l’historique Git.

### 🧱 Exemple :

```bash
A -- B -- C
```

* Ici, `C` est un commit normal, son parent est `B`.

### 📦 Contenu :

* Des fichiers modifiés (staging area → commit)
* Un message de commit (`-m "message"`)
* Des métadonnées (auteur, date, hash)
* **Un seul parent commit**

### 🧭 Cas typiques :

* Tu fais `git commit -m "fix: bug du login"`
* Tu modifies du code dans ta branche sans interaction avec d'autres branches

---

## 🔸 2. Le commit de merge

### ✅ Définition :

Un **merge commit** est créé lorsqu’on **fusionne deux branches** (par ex. `feature` → `main`).
Il a **deux parents ou plus**.

### 🧱 Exemple :

```bash
      D --- E  (branche feature)
     /
A -- B -- C ---- M
                ↑
           (merge commit)
```

* `M` est un **merge commit**.
* Il a **deux parents** :

  * le dernier commit de `main` (`C`)
  * le dernier commit de `feature` (`E`)

### 📦 Contenu :

* Combine le contenu des deux branches
* Conserve l’historique complet de chaque branche
* Contient un message généré automatiquement, souvent :

  ```
  Merge branch 'feature' into main
  ```

---

## 🔀 3. Comparaison directe

| Caractéristique          | Commit normal                         | Commit de merge              |
| ------------------------ | ------------------------------------- | ---------------------------- |
| Nombre de parents        | 1                                     | 2 (ou +)                     |
| But principal            | Sauvegarder des modifications locales | Fusionner deux historiques   |
| Création                 | `git commit -m "message"`             | `git merge branch`           |
| Peut être "fast-forward" | Oui                                   | Non (par définition)         |
| Historique               | Linéaire                              | Peut diverger et se recoller |
| Message                  | Personnalisé                          | Automatique (modifiable)     |
| Exemple de hash parent   | `Parent: abc123`                      | `Parents: abc123, def456`    |

---

## 🧩 4. Exemple concret

### 🌿 Situation :

Tu as deux branches :

```bash
main:     A -- B
feature:       \-- C -- D
```

Tu fais :

```bash
git checkout main
git merge feature
```

Résultat :

```bash
A -- B -------- M
       \      /
        C -- D
```

* `M` est le **merge commit**
* Il combine les changements de `main` et `feature`
* L’historique reste complet

---

## ⚙️ 5. Alternative : éviter le merge commit

Si tu veux **intégrer une branche sans créer de commit de merge**, tu peux utiliser :

```bash
git merge --ff-only
```

ou encore :

```bash
git rebase main
```

Cela **réécrit l’historique** pour qu’il paraisse linéaire, sans commit de merge.

---

## 💡 En résumé

| Type                | Description courte          | Parents | Commande typique          |
| ------------------- | --------------------------- | ------- | ------------------------- |
| **Commit normal**   | Enregistre une modification | 1       | `git commit -m "message"` |
| **Commit de merge** | Fusionne deux branches      | 2+      | `git merge feature`       |

---

Souhaites-tu que je t’ajoute un **schéma visuel (diagramme Git)** montrant clairement la différence entre un commit simple et un merge commit ?

![alt text](image.png)
