**IPFS**, ou **InterPlanetary File System**, est un **protocole de distribution de fichiers pair-à-pair (P2P)** conçu pour rendre le web **plus décentralisé, résilient, et efficace**.

---

### 🧠 En résumé :

> IPFS est une **alternative au HTTP**. Au lieu de localiser un fichier via son **emplacement** (comme une URL), IPFS le localise via son **contenu** (grâce à un **hash cryptographique**).

---

### 📦 Fonctionnement clé :

1. **Stockage par contenu (content-addressed)** :

   * Chaque fichier est découpé en blocs.
   * Chaque bloc est identifié par un **hash unique** (ex: `Qm123abc...`).
   * Quand vous ajoutez un fichier, IPFS calcule le hash, et ce hash devient son adresse.

2. **Réseau décentralisé** :

   * Les fichiers sont partagés entre **nœuds IPFS** (ordinateurs sur le réseau).
   * Vous ne téléchargez pas un fichier depuis **un seul serveur**, mais depuis **plusieurs pairs** qui le possèdent.

3. **Caching & efficacité** :

   * Une fois un fichier téléchargé, il peut être servi à d’autres.
   * Moins de duplication, meilleure tolérance aux pannes.

---

### 📍 Exemple concret :

* Avec HTTP :
  `https://monserveur.com/chatgpt-guide.pdf`
* Avec IPFS :
  `ipfs://QmXyz123abc...`
  (le hash pointe directement vers le contenu, peu importe où il est stocké)

---

### 🔒 Avantages :

* **Décentralisation** : pas de point de défaillance unique.
* **Résilience** : contenu toujours disponible tant que quelqu’un le partage.
* **Intégrité** : le hash garantit que le fichier n’a pas été modifié.
* **Versioning** : via IPNS ou d'autres mécanismes, on peut créer des liens "mutables".

---

### ⚙️ Utilisation typique :

* Distribution de contenu immuable (images, vidéos, documents)
* Blockchain et Web3 (ex: NFT avec métadonnées stockées sur IPFS)
* Archiver des données (ex: sites web statiques ou fichiers scientifiques)

---

Si tu veux l’essayer :

```bash
# Installer IPFS
ipfs init
ipfs daemon

# Ajouter un fichier
ipfs add monfichier.txt

# Obtenir l’adresse IPFS
> added QmXyz123abc monfichier.txt
```
Parfait ! Voici un exemple simple d’utilisation d’**IPFS en Go** avec l’API HTTP d’un nœud IPFS local.

---

## ⚙️ Prérequis

1. **Installer IPFS** :
   → [https://docs.ipfs.tech/install/](https://docs.ipfs.tech/install/)

2. **Initialiser et lancer le daemon** :

   ```bash
   ipfs init
   ipfs daemon
   ```

3. Le daemon expose une API REST sur `http://127.0.0.1:5001`

---

## 🧪 Exemple Go : Ajouter un fichier à IPFS

### 📁 Structure :

```shell
main.go
```

### 📜 `main.go` :

```go
package main

import (
    "bytes"
    "fmt"
    "io/ioutil"
    "mime/multipart"
    "net/http"
    "os"
)

func main() {
    filePath := "example.txt"
    file, err := os.Open(filePath)
    if err != nil {
        panic(err)
    }
    defer file.Close()

    var buf bytes.Buffer
    writer := multipart.NewWriter(&buf)
    part, err := writer.CreateFormFile("file", filePath)
    if err != nil {
        panic(err)
    }

    content, err := ioutil.ReadAll(file)
    if err != nil {
        panic(err)
    }
    part.Write(content)
    writer.Close()

    // Requête vers l’API IPFS
    req, err := http.NewRequest("POST", "http://localhost:5001/api/v0/add", &buf)
    if err != nil {
        panic(err)
    }
    req.Header.Set("Content-Type", writer.FormDataContentType())

    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()

    respBody, _ := ioutil.ReadAll(resp.Body)
    fmt.Println("Réponse IPFS:", string(respBody))
}
```

---

## 📄 Fichier d'exemple :

Crée un fichier `example.txt` avec n'importe quel contenu :

```bash
echo "Bonjour IPFS depuis Go!" > example.txt
```

---

## 🚀 Résultat :

Quand tu exécutes le code :

```bash
go run main.go
```

Tu obtiens une sortie comme :

```json
{"Name":"example.txt","Hash":"QmXYZ...","Size":"123"}
```

Tu peux ensuite accéder au fichier via une passerelle :

```
https://ipfs.io/ipfs/QmXYZ...
```

---
