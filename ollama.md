Bien sûr ! Ollama est un outil open-source qui permet de faire tourner localement des modèles de langage (LLM) comme LLaMA, Mistral, Gemma, etc., avec une interface simple en ligne de commande. C’est pratique si tu veux utiliser un LLM sans envoyer de données sur le cloud.

---

## 🧰 Prérequis

* Un ordinateur avec **macOS**, **Linux**, ou **Windows (WSL)**
* **Docker** n’est **pas nécessaire**, Ollama fonctionne en natif.
* Une bonne quantité de RAM (au moins 8-16 Go recommandés selon le modèle)

---

## 🛠️ Installation

### Sur macOS

```bash
brew install ollama
```

### Sur Linux

```bash
curl -fsSL https://ollama.com/install.sh | sh
```

### Sur Windows

* Installer [WSL](https://docs.microsoft.com/fr-fr/windows/wsl/install) + Ubuntu
* Puis utiliser le script Linux ci-dessus dans WSL

---

## 🚀 Démarrage rapide

### 1. Lancer un modèle

```bash
ollama run mistral
```

Ceci télécharge et lance le modèle **Mistral**. Tu peux taper des messages ensuite (comme avec ChatGPT).

### 2. Lister les modèles installés

```bash
ollama list
```

### 3. Télécharger un autre modèle

```bash
ollama pull llama2
```

### 4. Supprimer un modèle

```bash
ollama remove mistral
```

---

## 🧠 Exemples de modèles disponibles

| Nom du modèle | Taille approx. | Usage                    |
| ------------- | -------------- | ------------------------ |
| `mistral`     | \~4GB          | Rapide, bon en général   |
| `llama2`      | \~7GB+         | Solide et bien équilibré |
| `gemma`       | \~2-5GB        | Léger, bon pour embedded |
| `codellama`   | \~7GB+         | Spécialisé en code       |
| `phi`         | \~1.5GB        | Très léger, rapide       |

Tu peux explorer tous les modèles sur : [https://ollama.com/library](https://ollama.com/library)

---

## 🧩 Utilisation via API

Ollama expose une API locale (par défaut sur `http://localhost:11434`).

Exemple d'appel en Python :

```python
import requests

response = requests.post(
    'http://localhost:11434/api/generate',
    json={
        'model': 'mistral',
        'prompt': 'Explique-moi la théorie de la relativité',
    }
)

print(response.json()['response'])
```

---

## 💡 Avantages de Ollama

* 📦 Installation facile
* 🧠 Fonctionne offline (pas de cloud)
* ⚡ Rapide si tu as du bon hardware
* 🛠️ Intégration facile avec API ou terminal
* 📚 Nombreux modèles supportés

---

## 🧪 Utilisation avancée

* Créer un modèle custom :

  ```bash
  ollama create mon-modele -f Modelfile
  ```
* Exécuter des instructions spécifiques :

  ```bash
  ollama run mistral:instruct
  ```

---

## just une app FastAPI

Parfait ! Voici un **exemple minimal d’API web en FastAPI** qui utilise **Ollama** localement pour générer des réponses à des prompts.

---

## ⚙️ Prérequis

Avant de lancer l’API, assure-toi que :

1. **Ollama est installé et en cours d'exécution** (ex. : `ollama run mistral` une fois pour télécharger le modèle)
2. Tu as un environnement Python avec **FastAPI** et **requests** :

```bash
pip install fastapi uvicorn requests
```

---

## 🧠 Code complet : `main.py`

```python
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import requests

app = FastAPI()

OLLAMA_URL = "http://localhost:11434/api/generate"
MODEL_NAME = "mistral"  # ou "llama2", "gemma", etc.

class PromptRequest(BaseModel):
    prompt: str

class ResponseModel(BaseModel):
    response: str

@app.post("/chat", response_model=ResponseModel)
def chat(request: PromptRequest):
    payload = {
        "model": MODEL_NAME,
        "prompt": request.prompt,
        "stream": False  # on désactive le stream pour une réponse unique
    }

    try:
        res = requests.post(OLLAMA_URL, json=payload)
        res.raise_for_status()
        data = res.json()
        return {"response": data["response"]}
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
```

---

## ▶️ Lancer le serveur

```bash
uvicorn main:app --reload
```

---

## 🔍 Tester l’API

Utilise `curl`, Postman ou autre :

```bash
curl -X POST http://localhost:8000/chat \
    -H "Content-Type: application/json" \
    -d '{"prompt": "Explique-moi la gravité"}'
```

Réponse :

```json
{
  "response": "La gravité est une force fondamentale..."
}
```

---

## 🧪 Bonus : Swagger

Tu peux tester directement via Swagger UI :

* Ouvre : [http://localhost:8000/docs](http://localhost:8000/docs)

---

Souhaites-tu aussi :

* Ajouter du **streaming** (comme ChatGPT qui écrit progressivement) ?
* Ajouter un front-end (Vue/React) ?
* Dockeriser le tout avec Ollama intégré ?

## Just une api type RAG sur traitement de log

Parfait, tu veux une **API FastAPI** qui utilise **Ollama** pour répondre à des questions **basées sur des logs** (approche RAG = Retrieval-Augmented Generation).

Je vais te donner un **exemple minimal mais fonctionnel** avec :

* une route pour **ingérer des logs** dans une base locale (en mémoire ici, mais extensible)
* une route pour **poser une question** à partir de ces logs (RAG via recherche + Ollama)
* utilisation d’un **vector store simple en mémoire** avec `scikit-learn` (TF-IDF + cosine similarity)

---

## 📁 Structure proposée

```
app/
├── main.py         # FastAPI app
├── models.py       # Pydantic & log structure
├── rag.py          # RAG logic (search + call to Ollama)
```

---

## 🔧 Installation

```bash
pip install fastapi uvicorn requests scikit-learn numpy
```

---

## 🧠 `models.py`

```python
from pydantic import BaseModel
from typing import List

class LogEntry(BaseModel):
    id: int
    service: str
    level: str
    message: str

class LogIngestRequest(BaseModel):
    logs: List[LogEntry]

class QueryRequest(BaseModel):
    question: str

class RAGResponse(BaseModel):
    answer: str
    context: List[str]
```

---

## 🧠 `rag.py`

```python
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.metrics.pairwise import cosine_similarity
import requests

class RAGEngine:
    def __init__(self, model_name="mistral", ollama_url="http://localhost:11434"):
        self.logs = []
        self.vectorizer = TfidfVectorizer()
        self.model_name = model_name
        self.ollama_url = ollama_url

    def ingest_logs(self, new_logs):
        self.logs.extend(new_logs)

    def retrieve(self, query, top_k=3):
        if not self.logs:
            return []

        texts = [log["message"] for log in self.logs]
        tfidf = self.vectorizer.fit_transform(texts + [query])
        sims = cosine_similarity(tfidf[-1], tfidf[:-1])[0]
        top_indices = sims.argsort()[-top_k:][::-1]
        return [texts[i] for i in top_indices]

    def generate_answer(self, context, question):
        prompt = (
            "Tu es un assistant d'analyse de logs.\n"
            "Contexte :\n" + "\n".join(context) +
            f"\n\nQuestion : {question}\nRéponse :"
        )

        res = requests.post(f"{self.ollama_url}/api/generate", json={
            "model": self.model_name,
            "prompt": prompt,
            "stream": False
        })
        return res.json()["response"]
```

---

## 🚀 `main.py`

```python
from fastapi import FastAPI, HTTPException
from models import LogIngestRequest, QueryRequest, RAGResponse
from rag import RAGEngine

app = FastAPI()
rag = RAGEngine()

@app.post("/logs/ingest")
def ingest_logs(payload: LogIngestRequest):
    rag.ingest_logs([log.dict() for log in payload.logs])
    return {"status": "ok", "count": len(payload.logs)}

@app.post("/logs/query", response_model=RAGResponse)
def query_logs(request: QueryRequest):
    context = rag.retrieve(request.question)
    if not context:
        raise HTTPException(status_code=404, detail="Aucun log trouvé pour cette question.")
    
    answer = rag.generate_answer(context, request.question)
    return RAGResponse(answer=answer, context=context)
```

---

## 🔍 Exemple de test avec `curl`

### 1. Ingestion de logs :

```bash
curl -X POST http://localhost:8000/logs/ingest \
  -H "Content-Type: application/json" \
  -d '{
    "logs": [
      {"id": 1, "service": "auth", "level": "error", "message": "Token expired for user 123"},
      {"id": 2, "service": "api", "level": "info", "message": "User 456 fetched /dashboard"},
      {"id": 3, "service": "auth", "level": "warning", "message": "Multiple failed login attempts"}
    ]
  }'
```

### 2. Requête RAG :

```bash
curl -X POST http://localhost:8000/logs/query \
  -H "Content-Type: application/json" \
  -d '{"question": "Quels problèmes d’authentification ont eu lieu ?"}'
```

---

## ✅ Résultat attendu

```json
{
  "answer": "Il y a eu une expiration de token pour l'utilisateur 123 et plusieurs tentatives de connexion échouées.",
  "context": [
    "Token expired for user 123",
    "Multiple failed login attempts"
  ]
}
```

---
