Voici un **exemple minimal et clair** utilisant `null_resource` avec uniquement :

* des **variables d’input**,
* des **outputs**,
* et un `null_resource` qui utilise ces variables.

## 📁 Structure simple

```
main.tf
variables.tf
outputs.tf
```

---

## 🔹 **variables.tf**

```hcl
variable "message" {
  type        = string
  description = "Message à afficher dans le null_resource"
}

variable "count_number" {
  type        = number
  description = "Nombre d’itérations"
  default     = 1
}
```

---

## 🔹 **main.tf**

```hcl
resource "null_resource" "example" {
  # Utilisation des variables
  triggers = {
    message = var.message
    count   = var.count_number
  }

  provisioner "local-exec" {
    command = "echo Message: ${var.message}, Count: ${var.count_number}"
  }
}
```

➡️ Ici, `triggers` force le `null_resource` à être recréé lorsque les variables changent.

---

## 🔹 **outputs.tf**

```hcl
output "final_message" {
  value = "Vous avez fourni le message suivant : ${var.message}"
}

output "resource_id" {
  value = null_resource.example.id
}
```

---

## 🧪 Exécution

### **terraform.tfvars (exemple)**

```hcl
message = "Hello Terraform"
count_number = 3
```

### Ensuite :

```
terraform init
terraform apply
```

---

## Résultat attendu 🎉

* Le `local-exec` affiche :

```
Message: Hello Terraform, Count: 3
```

* Les outputs affichent :

```
final_message = "Vous avez fourni le message suivant : Hello Terraform"
resource_id = "...." 
```

---

Voici **plusieurs variantes utiles** avec `null_resource` pour que tu puisses choisir ce qui t'intéresse.
Je te montre **4 exemples pratiques**, chacun avec :

* variables d'input
* un ou plusieurs `null_resource`
* outputs
* une logique différente (liste, map, fichiers…)

---

# ✅ **Exemple 1 — Input simple (string + number) → Output**

*(C’est le plus minimal, déjà montré — je le garde pour cohérence)*

```hcl
variable "message" {
  type = string
}

variable "count_number" {
  type    = number
  default = 1
}

resource "null_resource" "example" {
  triggers = {
    message = var.message
    count   = var.count_number
  }

  provisioner "local-exec" {
    command = "echo ${var.message} (${var.count_number})"
  }
}

output "msg_output" {
  value = var.message
}
```

---

# ✅ **Exemple 2 — Input list → null_resource → Output list**

### variables.tf

```hcl
variable "items" {
  type = list(string)
}
```

### main.tf

```hcl
resource "null_resource" "item" {
  for_each = toset(var.items)

  triggers = {
    item = each.value
  }

  provisioner "local-exec" {
    command = "echo Processing item: ${each.value}"
  }
}
```

### outputs.tf

```hcl
output "processed_items" {
  value = [for k, r in null_resource.item : r.triggers.item]
}
```

### Résultat

Si `items = ["a","b","c"]`
→ output = `["a","b","c"]`

---

# ✅ **Exemple 3 — Input map → null_resource → Output map**

### variables.tf

```hcl
variable "config_map" {
  type = map(string)
}
```

### main.tf

```hcl
resource "null_resource" "map_items" {
  for_each = var.config_map

  triggers = {
    key   = each.key
    value = each.value
  }

  provisioner "local-exec" {
    command = "echo Key=${each.key} Value=${each.value}"
  }
}
```

### outputs.tf

```hcl
output "map_output" {
  value = {
    for k, r in null_resource.map_items : k => r.triggers.value
  }
}
```

---

# ✅ **Exemple 4 — Input string → null_resource → Output fichier généré**

### variables.tf

```hcl
variable "content" {
  type = string
}
```

### main.tf

```hcl
resource "null_resource" "file_writer" {
  triggers = {
    content = var.content
  }

  provisioner "local-exec" {
    command = "echo '${var.content}' > generated.txt"
  }
}
```

### outputs.tf

```hcl
output "generated_file_path" {
  value = "${path.module}/generated.txt"
}
```

---

# 🚀 Tu veux lequel approfondi ?

Je peux te fournir :

* un module complet prêt à l’emploi,
* un exemple avec `depends_on`,
* un usage avancé avec random_id ou templatefile,
* un example où `null_resource` génère plusieurs fichiers.

Tu veux approfondir lequel ?

Voici **un exemple complet** qui combine :

* `random_id`
* `null_resource`
* génération **de plusieurs fichiers**
* input variables
* outputs

C’est un modèle clair, prêt à copier-coller dans un module Terraform.

---

# ✅ **🎯 Objectif**

Pour chaque élément d’une liste d’inputs :

1. Générer un ID aléatoire unique (`random_id`)
2. Créer un fichier nommé `file_<item>_<random>.txt`
3. Y écrire du contenu basé sur l’input + l’ID

---

# 📁 Structure

```
variables.tf
main.tf
outputs.tf
```

---

# 🔹 variables.tf

```hcl
variable "items" {
  description = "Liste d'éléments pour lesquels créer un fichier"
  type        = list(string)
}

variable "content_prefix" {
  description = "Préfixe ajouté au contenu du fichier"
  type        = string
  default     = "Item prefix:"
}
```

---

# 🔹 main.tf

## 1️⃣ Générer un ID aléatoire par item

```hcl
resource "random_id" "file_id" {
  for_each = toset(var.items)

  byte_length = 4
}
```

---

## 2️⃣ Générer un fichier par item via null_resource

```hcl
resource "null_resource" "generate_file" {
  for_each = random_id.file_id

  triggers = {
    id      = each.value.hex
    item    = each.key
    content = "${var.content_prefix} ${each.key} - ID: ${each.value.hex}"
  }

  provisioner "local-exec" {
    command = <<EOF
echo "${var.content_prefix} ${each.key} - ID: ${each.value.hex}" > "file_${each.key}_${each.value.hex}.txt"
EOF
  }
}
```

---

# 🔹 outputs.tf

```hcl
output "generated_files" {
  description = "Liste des fichiers générés"
  value = [
    for k, r in null_resource.generate_file :
    "file_${k}_${r.triggers.id}.txt"
  ]
}

output "items_with_ids" {
  description = "Map item => ID généré"
  value = {
    for k, r in random_id.file_id :
    k => r.hex
  }
}
```

---

# 📌 Exemple d’utilisation

### terraform.tfvars

```hcl
items = ["apple", "banana", "cherry"]
content_prefix = "Fruit:"
```

---

# 📈 Résultat généré

Dans le dossier du module, tu obtiendras par exemple :

```
file_apple_a93bd12f.txt
file_banana_7cd91f10.txt
file_cherry_12ab98df.txt
```

Chaque fichier contient quelque chose comme :

```
Fruit: apple - ID: a93bd12f
```

---

Pour utiliser `null_resource`, tu dois déclarer le **provider `null`** dans ton code Terraform.
Voici la déclaration officielle :

# ✅ **Déclaration du provider null**

```hcl
terraform {
  required_providers {
    null = {
      source  = "hashicorp/null"
      version = "~> 3.0"
    }
  }
}
```

Ensuite tu l’actives simplement avec :

```hcl
provider "null" {}
```

---

# 📌 Exemple complet minimal

```hcl
terraform {
  required_providers {
    null = {
      source  = "hashicorp/null"
      version = "~> 3.0"
    }
  }
}

provider "null" {}

resource "null_resource" "example" {
  triggers = {
    foo = "bar"
  }
}
```

---

# 🔍 Notes importantes

* Le provider `null` appartient à HashiCorp depuis Terraform 0.13+
* Il n’est plus chargé automatiquement → tu dois le déclarer
* `version ~> 3.0` est la dernière version stable (3.x)

---

Si tu veux, je peux te montrer :

* comment combiner `null_resource` avec un autre provider (local, random, template, etc.)
* comment en faire un **module**
* ou comment le remplacer proprement (car il est "deprecated" pour certains cas)

Tu veux voir quoi ?

Voici **un exemple complet et propre** utilisant **3 providers** ensemble :

* **local** → pour créer un fichier
* **random** → pour générer un ID aléatoire
* **template** → pour générer le contenu du fichier à partir d’un template

Le tout sans `null_resource`, car ces providers permettent déjà de faire tout proprement.

---

# ✅ **Exemple complet avec local + random + template**

## 📁 Fichiers :

```
main.tf
template.tpl
variables.tf
outputs.tf
```

---

# 🔹 **main.tf**

```hcl
terraform {
  required_providers {
    local = {
      source  = "hashicorp/local"
      version = "~> 2.4"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
    template = {
      source  = "hashicorp/template"
      version = "~> 2.2"
    }
  }
}

provider "local" {}
provider "random" {}
provider "template" {}

# 1️⃣ Génère un ID aléatoire
resource "random_id" "example" {
  byte_length = 4
}

# 2️⃣ Remplit un template
data "template_file" "example" {
  template = file("${path.module}/template.tpl")

  vars = {
    name = var.name
    id   = random_id.example.hex
  }
}

# 3️⃣ Crée un fichier local avec le contenu du template
resource "local_file" "example" {
  filename = "${path.module}/generated_${var.name}_${random_id.example.hex}.txt"
  content  = data.template_file.example.rendered
}
```

---

# 🔹 **variables.tf**

```hcl
variable "name" {
  type        = string
  description = "Nom utilisé dans le template"
}
```

---

# 🔹 **template.tpl**

```
Hello {{name}}!

Here is your generated ID:
{{id}}
```

---

# 🔹 **outputs.tf**

```hcl
output "file_path" {
  value = local_file.example.filename
}

output "generated_id" {
  value = random_id.example.hex
}
```

---

# 🧪 **terraform.tfvars exemple**

```hcl
name = "Alice"
```

---

# 📈 Résultat généré

Un fichier comme :

```
generated_Alice_a9bc12ef.txt
```

avec ce contenu :

```
Hello Alice!

Here is your generated ID:
a9bc12ef
```

---


```json
{
    "product": "foo",
    "fqdn": "foo",
    "vs_port": 3250,
    "derogation": 0,
    "persistence": true,
    "resource_type": "BAR",
    "resources": [
        {
            "resource_name": "s234aze",
            "status": "ACTIVE",
            "port": 31000
        }
    ],
    "environment": "INT",
    "trier": "PAD",
    "apcode": "AP8977",
    "realm": "rl123"
}
```