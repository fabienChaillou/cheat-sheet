La **programmation green code** (ou **green coding**, **programmation verte**) désigne un ensemble de bonnes pratiques de développement logiciel visant à **réduire l’impact environnemental** des applications numériques. Elle s’inscrit dans une démarche plus large de **sobriété numérique**.

Voici les **principes fondamentaux du green code** :

---

### 🟢 1. **Efficacité énergétique**

Minimiser la consommation d’énergie de l’application, aussi bien côté **serveur** que **client** :

* Réduire la charge CPU/GPU.
* Diminuer les accès disque et la mémoire utilisée.
* Éviter les traitements inutiles ou redondants.

### 🟢 2. **Simplicité et sobriété fonctionnelle**

* Éviter les fonctionnalités gadgets ou peu utilisées.
* Rechercher la **valeur utile** pour l’utilisateur avant d’ajouter de nouvelles fonctionnalités.
* Favoriser des **interfaces légères**, sans animations superflues.

### 🟢 3. **Optimisation des ressources**

* Réduire la taille des pages web, scripts, images, vidéos, etc.
* Éviter les appels réseau ou API non essentiels.
* Cacher localement ce qui peut l’être (**caching**).
* Compresser les fichiers (HTML, CSS, JS, images, etc.).

### 🟢 4. **Durabilité logicielle**

* Écrire du code **maintenable**, **modulaire** et **documenté**.
* Favoriser la **réutilisation** de composants existants.
* Assurer la **compatibilité avec des équipements plus anciens**, pour prolonger leur durée de vie.

### 🟢 5. **Moindre impact infrastructurel**

* Éviter de surdimensionner l’infrastructure cloud.
* Réduire le nombre de microservices si cela complexifie inutilement.
* Scripter les déploiements pour mieux contrôler les ressources utilisées.

### 🟢 6. **Mesure de l’impact**

* Utiliser des outils pour mesurer les performances et la consommation (ex. : EcoIndex, Scaphandre, PowerAPI).
* Intégrer des KPI environnementaux dans les processus DevOps.

### 🟢 7. **Éco-conception dès la phase de design**

* Intégrer les préoccupations écologiques dès la **conception fonctionnelle et technique**.
* Choisir des architectures sobres, simples et bien adaptées au besoin.

---

### 🌱 Exemples concrets

* Préférer le **format WebP** aux JPEG pour les images web.
* Utiliser une **pagination** plutôt qu’un chargement infini.
* Privilégier le **dark mode** sur écran OLED.
* Réduire la fréquence des tâches cron ou des batchs.
* Éviter les boucles inutiles ou les appels réseau répétés.

---

### 🧰 Outils utiles

* [EcoIndex](https://ecoindex.fr) : score écologique d’une page web.
* [GreenFrame.io](https://greenframe.io/) : mesure de l’empreinte carbone d’une app web.
* [Scaphandre](https://hubblo-org.github.io/scaphandre/) : mesure de la consommation électrique des processus Linux.

---

Souhaites-tu un exemple de code optimisé selon ces principes ? Ou un guide pour intégrer le green code dans un projet existant ?

## example de code optimisé

Voici un **exemple simple d'application web Python avec FastAPI**, optimisée selon les **principes de green code**. Elle fournit un petit service d'affichage de messages, en appliquant des principes de sobriété numérique.

---

### ⚙️ Objectif :

Créer une API REST minimaliste pour consulter une liste de messages pré-enregistrés, avec un cache local, une pagination, peu de dépendances, et une empreinte mémoire légère.

---

### 📁 Structure du projet

```
green_api/
├── main.py
├── models.py
├── data.py
└── requirements.txt
```

---

### 📜 `requirements.txt` (le plus minimal possible)

```txt
fastapi==0.110.0
uvicorn[standard]==0.27.0
```

---

### 🧱 `models.py`

```python
from pydantic import BaseModel

class Message(BaseModel):
    id: int
    content: str
```

---

### 🗃️ `data.py`

👉 Données statiques en mémoire (pas de base de données inutilement énergivore pour ce petit service)

```python
from models import Message

MESSAGES = [
    Message(id=1, content="Bienvenue !"),
    Message(id=2, content="Voici un exemple de message sobre."),
    Message(id=3, content="Le green code, c’est cool 😎 !"),
    Message(id=4, content="Utilisez des ressources avec parcimonie."),
    Message(id=5, content="Ne surchargez pas vos serveurs !"),
]
```

---

### 🚀 `main.py`

👉 FastAPI minimal, avec pagination, cache, et headers explicites

```python
from fastapi import FastAPI, Query
from fastapi.responses import JSONResponse
from typing import List
from data import MESSAGES
from models import Message
from functools import lru_cache

app = FastAPI(title="Green API", docs_url=None, redoc_url=None)  # Moins d'UI = moins de JS

@lru_cache()
def get_cached_messages() -> List[Message]:
    # Cache simple (pas de DB ni de relecture disque)
    return MESSAGES

@app.get("/messages", response_model=List[Message])
def list_messages(skip: int = Query(0, ge=0), limit: int = Query(3, le=10)):
    """
    Récupère une liste paginée de messages.
    """
    all_messages = get_cached_messages()
    return JSONResponse(content=[msg.dict() for msg in all_messages[skip: skip + limit]])
```

---

### ✅ Principes appliqués ici :

| Principe                   | Commentaire                                             |
| -------------------------- | ------------------------------------------------------- |
| **Simplicité**             | Pas de base de données, pas de fonctionnalités inutiles |
| **Efficacité**             | Pagination, cache mémoire (`@lru_cache`)                |
| **Sobriété fonctionnelle** | Une seule route API                                     |
| **Réduction du transfert** | Pas de Swagger UI, pas de redondance JSON               |
| **Réutilisabilité**        | Messages modèles Pydantic réutilisables                 |
| **Modularité**             | Fichiers séparés et cohérents                           |

---

### 🧪 Lancer l’application :

```bash
uvicorn main:app --host 0.0.0.0 --port 8000 --workers 1
```

➡️ Essayez :
`http://localhost:8000/messages?skip=0&limit=2`

---

