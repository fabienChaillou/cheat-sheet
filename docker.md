Voici un **aide-mémoire Docker** complet et structuré, parfait pour retrouver rapidement les commandes et concepts essentiels lors du développement, des tests ou de la mise en production.

---

# 🐳 Aide-Mémoire Docker

## ⚙️ 1. Concepts Clés

* **Image** : Snapshot d’un système avec une app prête à tourner.
* **Conteneur** : Instance d’une image en cours d’exécution.
* **Dockerfile** : Script de build d’image.
* **Volume** : Répertoire persistant partagé entre hôte et conteneur.
* **Réseau** : Communication entre conteneurs ou avec l’extérieur.

---

## 📦 2. Images

### 📥 Télécharger une image

```bash
docker pull nginx
```

### 🔍 Rechercher une image

```bash
docker search nginx
```

### 📋 Lister les images

```bash
docker images
```

### ❌ Supprimer une image

```bash
docker rmi nginx
```

---

## 🚀 3. Conteneurs

### ▶️ Lancer un conteneur

```bash
docker run -d -p 8080:80 --name mon-nginx nginx
```

### 🛑 Arrêter un conteneur

```bash
docker stop mon-nginx
```

### ▶️ Relancer un conteneur arrêté

```bash
docker start mon-nginx
```

### 🔁 Redémarrer un conteneur

```bash
docker restart mon-nginx
```

### 🗑️ Supprimer un conteneur

```bash
docker rm mon-nginx
```

### 📋 Lister les conteneurs

```bash
docker ps         # Conteneurs actifs
docker ps -a      # Tous les conteneurs
```

---

## 📂 4. Volumes & Montages

### Monter un volume :

```bash
docker run -v mon-volume:/data nginx
```

### Monter un dossier local :

```bash
docker run -v $(pwd)/site:/usr/share/nginx/html nginx
```

### Lister les volumes :

```bash
docker volume ls
```

---

## 🧱 5. Dockerfile - Exemple de base

```Dockerfile
FROM python:3.12-slim
WORKDIR /app
COPY . .
RUN pip install -r requirements.txt
CMD ["python", "app.py"]
```

### Builder une image :

```bash
docker build -t mon-app .
```

### Tagger une image :

```bash
docker tag mon-app monuser/mon-app:latest
```

---

## 🔄 6. Entrer dans un conteneur

### Lancer un shell interactif :

```bash
docker exec -it mon-nginx bash      # ou sh
```

---

## 🔍 7. Logs et Stats

### Voir les logs d’un conteneur :

```bash
docker logs mon-nginx
```

### Suivre les logs :

```bash
docker logs -f mon-nginx
```

### Stats live :

```bash
docker stats
```

---

## 🌐 8. Réseaux

### Créer un réseau :

```bash
docker network create mon-reseau
```

### Lancer des conteneurs sur un réseau :

```bash
docker run -d --name db --network mon-reseau postgres
docker run -d --name web --network mon-reseau nginx
```

---

## 🧹 9. Nettoyage

### Supprimer tous les conteneurs arrêtés :

```bash
docker container prune
```

### Supprimer toutes les images non utilisées :

```bash
docker image prune -a
```

---

## 🧪 10. Docker Compose (mini rappel)

### Fichier `docker-compose.yml` :

```yaml
version: '3'
services:
  web:
    image: nginx
    ports:
      - "8080:80"
```

### Commandes Compose :

```bash
docker-compose up -d
docker-compose down
```

---
