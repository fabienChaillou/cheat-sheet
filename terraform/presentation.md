Bien sûr 👍

Commençons par une **présentation claire de Terraform**, puis je te montrerai une **démonstration complète** (exécutable sur ta machine).

---

## 🧩 Présentation de **Terraform**

### 🌍 Qu’est-ce que Terraform ?

**Terraform** est un outil open source développé par **HashiCorp** pour gérer l’infrastructure sous forme de code (**IaC – Infrastructure as Code**).

Il permet de **décrire**, **provisionner** et **gérer** des ressources cloud (AWS, Azure, GCP, etc.), mais aussi locales (VMs, Docker, Kubernetes, etc.) via un **langage déclaratif** appelé **HCL (HashiCorp Configuration Language)**.

---

### 🚀 Avantages

* ✅ **Automatisation complète** de l’infrastructure.
* ✅ **Versionnable** avec Git (comme du code).
* ✅ **Multi-cloud** : un seul outil pour gérer AWS, Azure, GCP, etc.
* ✅ **Idempotent** : répéter `terraform apply` produit toujours le même résultat.
* ✅ **Planification avant exécution** (`terraform plan`) : tu vois les changements avant qu’ils ne soient appliqués.

---

### ⚙️ Cycle de vie d’un déploiement Terraform

1. **Définir** l’infrastructure (`main.tf`, `variables.tf`, etc.)
2. **Initialiser** le projet :

   ```bash
   terraform init
   ```
3. **Vérifier le plan d’exécution** :

   ```bash
   terraform plan
   ```
4. **Appliquer le plan** :

   ```bash
   terraform apply
   ```
5. **Détruire l’infrastructure** :

   ```bash
   terraform destroy
   ```

---

## 🧪 Démo simple : créer un conteneur Docker avec Terraform

Voici un exemple minimal **exécutable localement**, sans compte cloud.

### 🧰 Prérequis

* Installer [Terraform](https://developer.hashicorp.com/terraform/downloads)
* Installer [Docker](https://www.docker.com/)

---

### 📁 Arborescence du projet

```
terraform-docker-demo/
├── main.tf
```

---

### 📜 Contenu de `main.tf`

```hcl
# Spécifie le provider Docker
terraform {
  required_providers {
    docker = {
      source  = "kreuzwerker/docker"
      version = "~> 3.0"
    }
  }
}

provider "docker" {}

# Crée une image Docker nginx
resource "docker_image" "nginx" {
  name = "nginx:latest"
}

# Crée un conteneur basé sur cette image
resource "docker_container" "nginx_container" {
  name  = "demo-nginx"
  image = docker_image.nginx.image_id
  ports {
    internal = 80
    external = 8080
  }
}
```

---

### ▶️ Commandes à exécuter

```bash
# 1. Initialisation du projet
terraform init

# 2. Vérifier le plan
terraform plan

# 3. Appliquer le plan
terraform apply -auto-approve
```

🟢 Ensuite, tu peux vérifier que le conteneur tourne :

```bash
docker ps
```

Et accéder à ton serveur Nginx sur [http://localhost:8080](http://localhost:8080)

---

### 🧹 Pour tout détruire

```bash
terraform destroy -auto-approve
```

---

### 💡 Exemple de sortie (terraform apply)

```
docker_image.nginx: Creating...
docker_image.nginx: Creation complete after 3s [id=sha256:...]
docker_container.nginx_container: Creating...
docker_container.nginx_container: Creation complete after 1s [id=abc123]

Apply complete! Resources: 2 added, 0 changed, 0 destroyed.
```

---

## 🔒 En résumé

| Concept       | Description                                                   |
| ------------- | ------------------------------------------------------------- |
| **Terraform** | Outil IaC pour gérer les ressources cloud/locales             |
| **HCL**       | Langage déclaratif pour décrire l’infrastructure              |
| **Provider**  | Plugin pour interagir avec une plateforme (AWS, Docker, etc.) |
| **Resource**  | Élément à créer (VM, conteneur, réseau...)                    |
| **State**     | Fichier `.tfstate` qui garde la trace de ce qui a été déployé |

---

Souhaites-tu que je te montre ensuite une **démo cloud** (ex : création d’une instance EC2 sur AWS avec Terraform) ou que l’on reste sur des **démos locales** (Docker, VM, Kubernetes) ?

Parfait ! On va rester sur du **100% local**, simple et rapide, pour bien voir Terraform en action sans cloud. On va créer un **conteneur Docker Nginx** comme exemple pratique.

---

## 1️⃣ Prérequis

* **Terraform** installé : `terraform -v`
* **Docker** installé et en fonctionnement : `docker ps`

---

## 2️⃣ Structure du projet

Crée un dossier pour la demo :

```
terraform-docker-demo/
└── main.tf
```

---

## 3️⃣ Contenu du fichier `main.tf`

```hcl
# Définition du provider Docker
terraform {
  required_providers {
    docker = {
      source  = "kreuzwerker/docker"
      version = "~> 3.0"
    }
  }
}

provider "docker" {}

# Création de l'image Docker Nginx
resource "docker_image" "nginx" {
  name = "nginx:latest"
}

# Création d'un conteneur basé sur l'image
resource "docker_container" "nginx_container" {
  name  = "demo-nginx"
  image = docker_image.nginx.image_id
  ports {
    internal = 80
    external = 8080
  }
}
```

✅ Ici on définit **une image Docker** et **un conteneur exposé sur le port 8080**.

---

## 4️⃣ Commandes Terraform

Depuis le dossier du projet :

```bash
# Initialiser Terraform (télécharge le provider Docker)
terraform init

# Voir le plan (ce que Terraform va créer)
terraform plan

# Appliquer le plan (crée les ressources)
terraform apply -auto-approve
```

Tu devrais voir une sortie comme :

```
docker_image.nginx: Creating...
docker_image.nginx: Creation complete after 2s
docker_container.nginx_container: Creating...
docker_container.nginx_container: Creation complete after 1s

Apply complete! Resources: 2 added, 0 changed, 0 destroyed.
```

---

## 5️⃣ Vérifier que ça fonctionne

```bash
docker ps
```

Tu devrais voir ton conteneur `demo-nginx` actif.
Accède à [http://localhost:8080](http://localhost:8080) pour voir la page par défaut de Nginx.

---

## 6️⃣ Pour tout supprimer

```bash
terraform destroy -auto-approve
```

Le conteneur et l’image sont automatiquement supprimés.

---

💡 Astuce : chaque fois que tu modifies `main.tf`, tu peux refaire `terraform plan` puis `terraform apply` pour mettre à jour ton infrastructure **idempotemment**.

---

