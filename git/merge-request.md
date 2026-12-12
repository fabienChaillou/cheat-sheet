Bonne question 👌

Une **MR** (Merge Request) et une **PR** (Pull Request) désignent **la même chose**, mais selon la plateforme utilisée :

| Plateforme | Terme utilisé          | Signification                                            |
| ---------- | ---------------------- | -------------------------------------------------------- |
| **GitHub** | **Pull Request (PR)**  | Demande de *fusion* de code d’une branche vers une autre |
| **GitLab** | **Merge Request (MR)** | Demande de *fusion* de code d’une branche vers une autre |

---

### 🧩 Concrètement

Quand tu travailles sur un projet collaboratif, tu ne modifies **pas directement la branche principale** (`main` ou `master`).
Tu :

1. Crées une **branche** pour ton changement (`feature/login`, `fix/bug-42`, etc.)
2. Fais tes **commits** dessus.
3. Crées une **PR** (sur GitHub) ou une **MR** (sur GitLab) pour demander à fusionner cette branche dans la branche principale.

---

### 🚦Ce que permet une MR/PR

* **Discussion / revue de code** : d’autres membres peuvent commenter tes modifications avant qu’elles soient fusionnées.
* **CI/CD automatique** : les tests ou validations sont souvent lancés automatiquement.
* **Historique propre** : les changements sont clairement associés à une feature ou un bug.
* **Validation manuelle** : un mainteneur peut approuver et fusionner la MR/PR.

---

### 💡 Exemple typique

```bash
# Créer une branche
git checkout -b feature/add-login

# Travailler et committer
git add .
git commit -m "Add login endpoint"

# Pousser la branche
git push origin feature/add-login
```

Ensuite :

* Sur **GitHub**, tu ouvres une **Pull Request**.
* Sur **GitLab**, tu ouvres une **Merge Request**.

Tu demandes alors :

> « Merci de fusionner ma branche `feature/add-login` dans `main`. »

---
