Voici un **aide-mémoire Helm** clair et structuré pour t'aider à utiliser Helm efficacement au quotidien. Il couvre les commandes essentielles, la structure des charts, les bonnes pratiques, et quelques astuces.

---

# 🧠 Aide-Mémoire Helm

## 📦 1. Helm - Concepts Clés

* **Chart** : paquet Helm (template + valeurs)
* **Release** : déploiement d’un chart dans un cluster
* **Repository** : dépôt de charts

---

## 🔧 2. Commandes Essentielles

### 📁 Créer un nouveau chart

```bash
helm create mon-chart
```

### 🔍 Rechercher un chart

```bash
helm search hub nginx         # Dans Artifact Hub
helm search repo nginx        # Dans les repos locaux
```

### ➕ Ajouter un repo

```bash
helm repo add bitnami https://charts.bitnami.com/bitnami
helm repo update
```

### 📥 Installer un chart

```bash
helm install mon-release bitnami/nginx
```

### 🔁 Mettre à jour un chart

```bash
helm upgrade mon-release bitnami/nginx
```

### 🔄 Réinstaller (reset)

```bash
helm upgrade --install mon-release ./mon-chart
```

### 🗑️ Supprimer un release

```bash
helm uninstall mon-release
```

### 📋 Lister les releases

```bash
helm list -A           # Tous les namespaces
helm list -n mon-namespace
```

### 🔍 Voir les valeurs d’un chart

```bash
helm show values bitnami/nginx > values.yaml
```

### 🧪 Tester un chart localement

```bash
helm template ./mon-chart
```

### ✅ Lancer un test (si défini dans le chart)

```bash
helm test mon-release
```

---

## 🗂️ 3. Structure d’un Chart

```txt
mon-chart/
├── Chart.yaml         # Métadonnées du chart
├── values.yaml        # Valeurs par défaut
├── charts/            # Dépendances
├── templates/         # Manifests Kubernetes (avec Go templates)
│   ├── deployment.yaml
│   ├── service.yaml
│   └── _helpers.tpl   # Fonctions et helpers
```

---

## ✍️ 4. Templates – Astuces

### Accéder aux valeurs :

```yaml
{{ .Values.nomDeLaCle }}
```

### Conditionnelles :

```yaml
{{- if .Values.maCle }}
# contenu
{{- end }}
```

### Boucles :

```yaml
{{- range .Values.maListe }}
  - {{ . }}
{{- end }}
```

---

## 📦 5. Gestion des valeurs

### Installer avec des valeurs customisées :

```bash
helm install mon-release ./mon-chart -f custom-values.yaml
```

### Override en ligne :

```bash
helm install mon-release ./mon-chart --set image.tag=1.2.3
```

---

## 🔗 6. Dépendances

### Ajouter une dépendance :

```yaml
# Chart.yaml
dependencies:
  - name: redis
    version: 16.x.x
    repository: https://charts.bitnami.com/bitnami
```

```bash
helm dependency update
```

---

## 🧪 7. Linting et Validation

```bash
helm lint ./mon-chart
```

---

## 🔐 8. Secrets et Vaults

Pour chiffrer les valeurs sensibles :

* [helm-secrets](https://github.com/jkroepke/helm-secrets) (plugin)

---

## ⚙️ 9. Plugins utiles

```bash
helm plugin install https://github.com/jkroepke/helm-secrets
helm plugin install https://github.com/databus23/helm-diff
```

* `helm secrets` : pour gérer des secrets chiffrés
* `helm diff` : pour voir les différences avant upgrade

---

## 📌 10. Debug

```bash
helm upgrade --install mon-release ./mon-chart --dry-run --debug
```

---
