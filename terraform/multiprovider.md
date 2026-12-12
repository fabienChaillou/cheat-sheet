Parfait ! Passons à la **gestion multi-provider avec Terraform**. C’est très utile lorsque tu veux **provisionner des ressources sur plusieurs plateformes en même temps**, par exemple Docker local et AWS EC2.

Je vais te présenter la **conceptualisation**, puis un **exemple concret en local + AWS**.

---

## 1️⃣ Concept de multi-provider

Terraform permet de déclarer **plusieurs providers** dans le même projet :

```hcl
provider "docker" {
  # Provider local
}

provider "aws" {
  region = "us-east-1"
}
```

* Chaque provider gère **ses propres ressources**.
* Les ressources doivent spécifier **quel provider utiliser** si nécessaire :

```hcl
resource "docker_container" "nginx" {
  provider = docker
  name     = "demo-nginx"
  image    = "nginx:latest"
}
```

* Terraform crée un **state unique**, qui suit toutes les ressources même si elles sont sur des providers différents.

---

## 2️⃣ Exemple concret : Docker local + AWS S3

### a) Structure du projet

```
terraform-multi-provider/
├── main.tf
├── variables.tf
├── outputs.tf
```

---

### b) Providers (`main.tf`)

```hcl
provider "docker" {}

provider "aws" {
  region = "us-east-1"
}
```

---

### c) Ressources Docker (local)

```hcl
resource "docker_image" "nginx" {
  name = "nginx:latest"
}

resource "docker_container" "nginx" {
  name  = "multi-nginx"
  image = docker_image.nginx.image_id
  ports {
    internal = 80
    external = 8080
  }
}
```

---

### d) Ressources AWS (cloud)

```hcl
resource "aws_s3_bucket" "demo_bucket" {
  bucket = "terraform-multi-demo-12345"
  acl    = "private"
}
```

---

### e) Variables (`variables.tf`)

```hcl
variable "nginx_port" {
  type    = number
  default = 8080
}
```

---

### f) Outputs (`outputs.tf`)

```hcl
output "nginx_port" {
  value = docker_container.nginx.ports[0].external
}

output "s3_bucket_name" {
  value = aws_s3_bucket.demo_bucket.bucket
}
```

---

## 3️⃣ Commandes Terraform

```bash
terraform init
terraform plan
terraform apply -auto-approve
```

* Terraform va créer **le conteneur Nginx local** et **le bucket S3 AWS** en une seule opération.
* Le **state** contient **les deux types de ressources**, chacune sous son provider.

```bash
cat terraform.tfstate | jq '.resources[].type'
```

Sortie typique :

```
"docker_image"
"docker_container"
"aws_s3_bucket"
```

---

## 4️⃣ Points clés du multi-provider

1. **Providers multiples** peuvent coexister dans un seul projet.
2. Chaque **resource peut explicitement choisir son provider**.
3. Le **state unique** suit tout, ce qui permet de gérer local + cloud.
4. Permet la **réutilisation via modules** avec des **providers configurables**.

---

### 5️⃣ Astuce avancée : alias pour plusieurs instances d’un provider

Si tu veux **deux providers AWS différents**, tu peux utiliser **`alias`** :

```hcl
provider "aws" {
  alias  = "us_east"
  region = "us-east-1"
}

provider "aws" {
  alias  = "us_west"
  region = "us-west-2"
}

resource "aws_s3_bucket" "east_bucket" {
  provider = aws.us_east
  bucket   = "bucket-east"
}

resource "aws_s3_bucket" "west_bucket" {
  provider = aws.us_west
  bucket   = "bucket-west"
}
```

* Terraform peut gérer plusieurs comptes, régions ou fournisseurs **en parallèle**.
* Le **state** reste unique et traque toutes les ressources.

---

Si tu veux, je peux te faire **une démo complète locale multi-provider** avec :

* Docker local
* AWS S3 (ou autre service cloud simulé)
* Modules et variables

…pour voir **tout le flux multi-provider dans un seul projet**.

Veux‑tu que je fasse cette démo ?

Parfait ! On va créer une **demo complète multi-provider** qui combine **Docker local** et **AWS S3**, avec **modules, variables et outputs**, pour voir comment tout se gère dans un seul projet Terraform.

---

## 1️⃣ Structure du projet

```
terraform-multi-provider/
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
  default = "multi-demo-network"
}

variable "s3_bucket_name" {
  type    = string
  default = "terraform-multi-demo-12345"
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

output "s3_bucket_name" {
  value = aws_s3_bucket.demo_bucket.bucket
}
```

---

## 5️⃣ Main Terraform (`main.tf`)

```hcl
# ------------------
# Providers
# ------------------
provider "docker" {}

provider "aws" {
  region = "us-east-1"
}

# ------------------
# Docker local
# ------------------
resource "docker_network" "demo" {
  name = var.network_name
}

module "web_container" {
  source  = "./modules/nginx"
  name    = "multi-nginx"
  port    = var.nginx_port
  network = docker_network.demo.name
}

# ------------------
# AWS S3
# ------------------
resource "aws_s3_bucket" "demo_bucket" {
  bucket = var.s3_bucket_name
  acl    = "private"
}
```

---

## 6️⃣ Commandes Terraform

```bash
terraform init
terraform plan
terraform apply -auto-approve
```

* Docker crée le **réseau + conteneur Nginx**.
* AWS crée le **bucket S3** dans la région us-east-1.
* Le **state** suit **toutes les ressources**, locales et cloud.

---

### Vérification

```bash
docker ps
docker network inspect multi-demo-network
aws s3 ls | grep terraform-multi-demo-12345
terraform output
```

Sortie typique :

```
nginx_container_name = "multi-nginx"
nginx_port = 8080
s3_bucket_name = "terraform-multi-demo-12345"
```

---

## 7️⃣ Points clés

1. **Multi-provider** : Docker local + AWS cloud dans le même projet.
2. **Modules** : Conteneur Nginx factorisé.
3. **Variables** : Paramétrage du port, du réseau et du nom du bucket.
4. **Outputs** : Informations réutilisables après déploiement.
5. **State unique** : Terraform sait exactement quelles ressources existent et où.
6. **Idempotence** : Modifie seulement ce qui change, laisse les autres ressources intactes.

---

### 🔹 Astuce avancée

Tu peux ajouter un **second provider AWS** avec `alias` pour gérer plusieurs comptes ou régions, et Terraform va suivre tout dans **le même state**.

---

Si tu veux, je peux te faire **un schéma d’architecture complet multi-provider**, comme celui qu’on avait fait pour Docker seul, mais cette fois **Docker + AWS S3** dans un seul projet Terraform.
