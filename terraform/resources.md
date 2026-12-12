Parfait ! Pour bien comprendre Terraform, il faut connaître les **types principaux de blocs dans un fichier `.tf`** : **resource, data, provider, module, output, variable, etc.** Je vais te présenter chacun avec des exemples simples.

---

## 1️⃣ **Provider**

Le **provider** est le plugin qui permet à Terraform de communiquer avec un service (AWS, Docker, GCP, Azure…).

```hcl
provider "docker" {}
provider "aws" {
  region = "us-east-1"
}
```

* Fournit les **fonctions pour créer/modifier/supprimer des ressources**.
* Chaque ressource appartient à un provider.

---

## 2️⃣ **Resource**

La **resource** est la **ressource que tu veux créer ou gérer** (VM, réseau, conteneur…).

```hcl
resource "docker_container" "nginx" {
  name  = "demo-nginx"
  image = "nginx:latest"
  ports {
    internal = 80
    external = 8080
  }
}
```

* Terraform va **provisionner cette ressource** lors de `terraform apply`.
* Chaque resource a un **type** (`docker_container`) et un **nom local** (`nginx`).

---

## 3️⃣ **Data Source**

Le **data source** te permet de **lire une ressource existante** sans la créer.
C’est utile pour récupérer des informations (image existante, subnet, VPC…).

```hcl
data "docker_registry_image" "nginx" {
  name = "nginx:latest"
}
```

* Terraform ne crée rien, il **lit l’état existant**.
* On peut ensuite utiliser ces informations dans d’autres ressources.

---

## 4️⃣ **Variable**

Les **variables** permettent de rendre ton code **paramétrable**.

```hcl
variable "nginx_port" {
  type    = number
  default = 8080
}

resource "docker_container" "nginx" {
  name  = "demo-nginx"
  image = "nginx:latest"
  ports {
    internal = 80
    external = var.nginx_port
  }
}
```

* Valeur par défaut : `default`.
* Valeur surchargée via `terraform.tfvars` ou ligne de commande.

---

## 5️⃣ **Output**

Les **outputs** permettent d’**afficher des informations** après l’exécution.

```hcl
output "nginx_port" {
  value = docker_container.nginx.ports[0].external
}
```

* Utile pour récupérer des infos à utiliser dans d’autres scripts ou modules.

---

## 6️⃣ **Module**

Un **module** est un **ensemble de ressources réutilisables**.

```hcl
module "web" {
  source = "./modules/nginx"
  port   = 8080
}
```

* Permet de **factoriser** et **réutiliser** du code Terraform.
* Chaque module peut avoir ses propres variables et outputs.

---

## 7️⃣ **Local**

Les **locals** sont des **valeurs calculées** ou constantes à utiliser dans le code.

```hcl
locals {
  app_name = "demo-app"
}

resource "docker_container" "nginx" {
  name  = local.app_name
  image = "nginx:latest"
}
```

* Utile pour éviter de répéter des valeurs partout.

---

## 8️⃣ **Terraform State et Import**

* Les **resources** sont créées et suivies dans le **state** (`terraform.tfstate`).
* Les **data sources** permettent de **lire l’existant**.
* Terraform peut **importer** une ressource existante dans le state :

```bash
terraform import docker_container.nginx demo-nginx
```

---

### 🔹 Schéma simplifié

```
Provider ──> Resource ──> State
          └─> Data Source ──> Lire l'existant
Module ──> Contient variables, resources, outputs
Variable ──> Paramètre
Output ──> Affichage
Local ──> Valeur calculée
```

---

Si tu veux, je peux te faire **un exemple complet avec Docker** qui utilise **variables, outputs, data sources, et module**, pour que tu voies **tous ces concepts en action en local**.

Veux‑tu que je fasse cet exemple ?

Parfait ! On va créer un **exemple complet local avec Docker** qui utilise **variables, outputs, data sources et module**, pour que tu voies tous les concepts en action.

---

## 1️⃣ Structure du projet

```
terraform-docker-demo/
├── main.tf
├── variables.tf
├── outputs.tf
└── modules/
    └── nginx/
        ├── main.tf
        └── variables.tf
```

---

## 2️⃣ Module Nginx (`modules/nginx/main.tf`)

```hcl
resource "docker_image" "nginx" {
  name = "nginx:latest"
}

resource "docker_container" "nginx" {
  name  = var.name
  image = docker_image.nginx.image_id
  ports {
    internal = 80
    external = var.port
  }
  networks_advanced {
    name = var.network
  }
}
```

### Variables du module (`modules/nginx/variables.tf`)

```hcl
variable "name" {
  type = string
}

variable "port" {
  type = number
}

variable "network" {
  type = string
}
```

---

## 3️⃣ Variables globales (`variables.tf`)

```hcl
variable "nginx_port" {
  type    = number
  default = 8080
}

variable "network_name" {
  type    = string
  default = "demo-network"
}
```

---

## 4️⃣ Outputs (`outputs.tf`)

```hcl
output "nginx_container_name" {
  value = module.web_container.name
}

output "nginx_port" {
  value = module.web_container.port
}
```

---

## 5️⃣ Main Terraform (`main.tf`)

```hcl
provider "docker" {}

# Création d'un réseau Docker
resource "docker_network" "demo" {
  name = var.network_name
}

# Lecture d'une image existante (Data Source)
data "docker_registry_image" "nginx_latest" {
  name = "nginx:latest"
}

# Module Nginx
module "web_container" {
  source  = "./modules/nginx"
  name    = "demo-nginx"
  port    = var.nginx_port
  network = docker_network.demo.name
}
```

---

## 6️⃣ Commandes Terraform

### Initialisation

```bash
terraform init
```

### Plan

```bash
terraform plan
```

* Terraform affiche **le réseau à créer** et **le conteneur via le module**.
* Le **data source** lit l’image Nginx existante sans la créer.

### Application

```bash
terraform apply -auto-approve
```

* Le réseau est créé.
* L’image Nginx est téléchargée si nécessaire.
* Le conteneur est créé via le **module**.

### Vérification

```bash
docker ps
docker network inspect demo-network
```

### Outputs

```bash
terraform output
```

Sortie typique :

```
nginx_container_name = "demo-nginx"
nginx_port = 8080
```

---

## 7️⃣ Modifier des paramètres

* Changer `nginx_port` → `9090` dans `variables.tf`.
* Refaire `terraform plan` et `terraform apply` : seul le conteneur est modifié, le réseau reste intact.

✅ Idempotence et suivi par le **state**.

---

## 8️⃣ Destruction

```bash
terraform destroy -auto-approve
```

Tout est supprimé proprement.

---

### 🔹 Concepts illustrés dans cette demo

| Concept     | Exemple dans la demo                 |
| ----------- | ------------------------------------ |
| Provider    | `docker`                             |
| Resource    | `docker_network`, `docker_container` |
| Module      | `modules/nginx`                      |
| Variable    | `nginx_port`, `network_name`         |
| Output      | `nginx_container_name`, `nginx_port` |
| Data Source | `docker_registry_image.nginx_latest` |
| State       | Suit le réseau et le conteneur       |

---

Si tu veux, je peux te faire **un schéma visuel de cette architecture**, pour voir **comment modules, resources, variables et state s’articulent ensemble**.

Veux‑tu que je fasse ce schéma ?

Parfait ! Je vais te présenter un **schéma d’architecture Terraform local** pour la demo Docker avec **modules, ressources, variables et state**.

---

### 🔹 Schéma d’architecture Terraform – Docker local

```
               ┌───────────────────────────────┐
               │         main.tf               │
               │                               │
               │  provider "docker"           │
               │  resource "docker_network"   │
               │  data "docker_registry_image"│
               │  module "web_container"      │
               └──────────────┬────────────────┘
                              │
                              ▼
                      ┌────────────────┐
                      │  Module nginx  │
                      │  modules/nginx │
                      │                │
                      │  resource "docker_image"     │
                      │  resource "docker_container" │
                      │  variables: name, port, network │
                      └──────────────┬────────────────┘
                                     │
                                     ▼
        ┌───────────────────────────────────────────────┐
        │               Docker Engine                   │
        │                                               │
        │  ┌───────────────┐     ┌───────────────┐     │
        │  │ Conteneur     │     │ Conteneur     │     │
        │  │ Nginx         │     │ Redis         │     │
        │  │ demo-nginx    │     │ demo-redis    │     │
        │  └───────────────┘     └───────────────┘     │
        │           │                   │             │
        │           │                   │             │
        │           └───────┬───────────┘             │
        │                   ▼                         │
        │             Réseau Docker: demo-network     │
        └───────────────────────────────────────────────┘
        
                         ┌───────────────────┐
                         │ terraform.tfstate │
                         │ (suivi des       │
                         │  resources et    │
                         │  modules)        │
                         └───────────────────┘
```

---

### 🔹 Explication du schéma

1. **`main.tf`** :

   * Définit le **provider**, le **réseau**, le **data source**, et le **module Nginx**.

2. **Module `modules/nginx`** :

   * Crée l’image Docker et le conteneur Nginx.
   * Reçoit **variables** depuis `main.tf` pour le nom, le port et le réseau.

3. **Docker Engine** :

   * Contient les **conteneurs physiques** (Nginx et Redis).
   * Tous deux connectés au **réseau Docker** défini par Terraform.

4. **`terraform.tfstate`** :

   * Suit **toutes les ressources** créées et gérées par Terraform.
   * Permet la **planification** (`terraform plan`) et la **modification** de manière idempotente.

5. **Data Source** :

   * Permet de **lire une image existante** sans la créer.

6. **Variables et Outputs** :

   * Les **variables** paramètrent le module et les ressources.
   * Les **outputs** exposent des informations utiles après déploiement (ex : port Nginx).

---

💡 Ce schéma montre **le flux de Terraform** :

```
Configuration (tf) → Terraform → Docker Engine
                   ↘ State (.tfstate) ↗
```

Le **state** est la mémoire de Terraform, garantissant que l’infrastructure réelle correspond à la configuration déclarative.

---
