`go-pass` est une implémentation en Go du gestionnaire de mots de passe `pass`, souvent surnommé "le gestionnaire de mots de passe standard Unix". Il stocke les mots de passe chiffrés avec GPG dans un dépôt Git local, ce qui en fait une solution simple, sécurisée, et facile à synchroniser.

---

### ⚙️ Étapes pour utiliser `go-pass` sur ton ordinateur local :

#### 1. **Installer les dépendances nécessaires**

* **GPG (pour chiffrer/déchiffrer les mots de passe)** :

  ```bash
  sudo apt install gnupg # sur Ubuntu/Debian
  brew install gnupg     # sur macOS
  ```

* **Git (pour versionner les mots de passe)** :

  ```bash
  sudo apt install git
  brew install git
  ```

#### 2. **Installer `go-pass`**

Il existe plusieurs projets Go qui réimplémentent `pass`. Le plus courant est [`gopass`](https://github.com/gopasspw/gopass), un gestionnaire compatible avec `pass` mais écrit en Go, souvent plus complet que `pass` lui-même.

Installation :

```bash
brew install gopass       # macOS
scoop install gopass      # Windows
sudo apt install gopass   # Debian/Ubuntu (ou via Snap)
```

Sinon, tu peux l’installer depuis Go :

```bash
go install github.com/gopasspw/gopass@latest
```

#### 3. **Créer une clé GPG (si tu n’en as pas)**

```bash
gpg --full-generate-key
```

* Type de clé : RSA et RSA
* Taille : 4096 bits
* Expiration : selon ton choix
* Nom/email/commentaire : choisis ce que tu veux

Liste tes clés :

```bash
gpg --list-secret-keys
```

Repère l'identifiant de ta clé (ex. `ABCD1234`).

#### 4. **Initialiser le magasin de mots de passe**

```bash
gopass init ABCD1234
```

* Remplace `ABCD1234` par ton ID de clé GPG
* Cela initialise un répertoire `.password-store` dans ton `$HOME` (ou autre selon config)
* Le contenu est chiffré et versionné par Git

#### 5. **Ajouter un mot de passe**

```bash
gopass insert mon/compte/email
```

Tu entres ensuite le mot de passe au clavier, il sera chiffré avec ta clé GPG.

#### 6. **Afficher un mot de passe**

```bash
gopass show mon/compte/email
```

#### 7. **Lister les entrées**

```bash
gopass ls
```

#### 8. **Synchroniser (optionnel, si tu as Git)**

Tu peux initialiser un repo Git pour synchroniser tes mots de passe :

```bash
cd ~/.password-store
git init
git remote add origin git@github.com:tonuser/tonrepo.git
git push -u origin master
```

---

### 🔐 Avantages de `gopass`

* CLI simple
* Intégration Git + GPG
* Peut être partagé entre plusieurs machines via Git
* Auto-complétion disponible

---

Souhaites-tu une interface graphique pour `gopass` ou une intégration avec un navigateur ?

Parfait ! Voici comment avoir **une interface graphique** ou **une intégration navigateur** avec `gopass`.

---

## 🖥️ Interface graphique pour `gopass`

### 1. **`qtpass` : une interface graphique universelle**

`QtPass` est une interface graphique pour `pass` (et compatible avec `gopass`).

#### 🔧 Installation :

* **Linux** : disponible dans les dépôts (`sudo apt install qtpass`)
* **macOS** : via Homebrew

  ```bash
  brew install --cask qtpass
  ```
* **Windows** : téléchargeable ici : [https://qtpass.org/#download](https://qtpass.org/#download)

#### ⚙️ Configuration initiale :

* Lance `QtPass`
* Dans les paramètres :

  * **Password store** : sélectionne le dossier `~/.password-store` (ou ton équivalent)
  * **GPG binary** : assure-toi que le chemin de `gpg` est correct
  * **Version control** : active Git si souhaité
  * **Executable** : tu peux pointer vers `gopass` au lieu de `pass` si besoin (dans les options avancées)

---

## 🌐 Intégration avec navigateur (via extension)

### 2. **`browserpass` : extension navigateur pour `pass/gopass`**

Permet de **remplir automatiquement les champs de login** dans Firefox ou Chrome.

#### 🔧 Étapes d'installation :

1. **Installer le module natif :**

   * macOS :

     ```bash
     brew install browserpass
     ```
   * Linux :

     ```bash
     sudo apt install browserpass-native
     ```
   * Arch :

     ```bash
     pacman -S browserpass
     ```

2. **Installer l’extension navigateur** :

   * [Browserpass pour Chrome](https://chrome.google.com/webstore/detail/browserpass-ce/naepdomgkenhinolocfifgehidddafch)
   * [Browserpass pour Firefox](https://addons.mozilla.org/fr/firefox/addon/browserpass-ce/)

3. **Configurer le lien avec `gopass` :**

   * Le backend `browserpass` est compatible avec `pass` ou `gopass`
   * Dans `~/.config/browserpass/config.json`, tu peux spécifier :

     ```json
     {
       "gpg_id": "ABCD1234",
       "path": "~/.password-store",
       "use_gopass": true
     }
     ```

---

## ✅ Résultat

* Tu as une interface graphique (`QtPass`) pour gérer les mots de passe facilement
* Tu peux remplir automatiquement les champs de login dans ton navigateur via `browserpass`

---

Souhaites-tu que je t’aide à configurer un de ces outils pas à pas sur ta machine (ou sur un OS spécifique) ?

Parfait ! Voici un guide **pas à pas** pour utiliser `gopass`, `QtPass`, et `browserpass` sur **macOS** :

---

## ✅ 1. Installer `gopass`, `gpg`, et `git`

Ouvre ton terminal et installe les outils nécessaires :

```bash
brew install gopass gnupg git
```

---

## ✅ 2. Créer ta clé GPG

Si tu n'as pas encore de clé GPG :

```bash
gpg --full-generate-key
```

* Choisis : `RSA and RSA`
* Taille : `4096`
* Expiration : selon ton choix
* Fournis nom et email
* Tape `gpg --list-secret-keys` ensuite pour obtenir ton ID de clé (ex. `ABCD1234`)

---

## ✅ 3. Initialiser le coffre `gopass`

```bash
gopass init ABCD1234
```

Remplace `ABCD1234` par ton ID de clé GPG.

---

## ✅ 4. Tester l’ajout et la lecture d’un mot de passe

```bash
gopass insert email/gmail
gopass show email/gmail
```

---

## ✅ 5. Installer l’interface graphique `QtPass`

```bash
brew install --cask qtpass
```

Puis ouvre **QtPass** depuis Spotlight ou le Launchpad.

### ⚙️ Configurer QtPass

* **Password store** : sélectionne `~/.password-store`
* **Executable** : change `pass` vers `gopass` si tu préfères l’utiliser
* **GPG binary** : `/usr/local/bin/gpg` ou celui de `which gpg`
* Active Git si tu veux versionner le coffre

---

## ✅ 6. Intégrer au navigateur avec `Browserpass`

### A. Installer l’extension navigateur

* [Chrome](https://chrome.google.com/webstore/detail/browserpass-ce/naepdomgkenhinolocfifgehidddafch)
* [Firefox](https://addons.mozilla.org/fr/firefox/addon/browserpass-ce/)

### B. Installer le module natif

```bash
brew install browserpass
brew install browserpass-native
```

### C. Activer la liaison avec ton navigateur

```bash
browserpass-setup
```

Ce script configure automatiquement les permissions de communication entre l'extension et ton système.

---

## ✅ 7. Vérification

* Ouvre une page de connexion dans ton navigateur
* Clique sur l’icône `browserpass`
* Tu devrais voir tes entrées `gopass`
* Clique pour remplir automatiquement les champs de connexion

---

Souhaites-tu un exemple de configuration ou un petit script pour automatiser ces étapes ?

