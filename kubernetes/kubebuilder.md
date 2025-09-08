Créer un **controller avec Kubebuilder** consiste à générer et implémenter la logique qui va observer une ressource Kubernetes (personnalisée ou native) et réagir à ses changements (création, mise à jour, suppression). Voici un guide pas à pas pour créer un controller avec Kubebuilder :

---

## ✅ Prérequis

* Go installé (≥ 1.20 recommandé)
* `kubectl` configuré pour accéder à un cluster (local ou distant)
* Docker (si tu veux builder des images)
* Kubebuilder installé :

  ```bash
  go install sigs.k8s.io/kubebuilder/cmd@latest
  ```

---

## 🔨 Étapes pour créer un controller

### 1. Créer un nouveau projet Kubebuilder

```bash
kubebuilder init --domain example.com --repo github.com/<ton_user>/<ton_repo>
```

* `--domain` : suffixe utilisé pour les CRDs (`.example.com`)
* `--repo` : chemin Go de ton projet

Cela crée une arborescence avec le manager, les fichiers de configuration Kustomize, etc.

---

### 2. Créer une ressource API + controller

```bash
kubebuilder create api --group web --version v1 --kind Website
```

Cela génère :

* La définition du CRD `Website`
* Les fichiers `api/v1/website_types.go` (où tu définis le spec/status)
* Un controller dans `controllers/website_controller.go`

Tu peux répondre "yes" à la génération du controller.

---

### 3. Définir la structure du CRD

Dans `api/v1/website_types.go` :

```go
type WebsiteSpec struct {
  URL string `json:"url"`
}

type WebsiteStatus struct {
  Available bool `json:"available"`
}
```

Puis mets à jour les validations avec des `+kubebuilder:validation` si besoin.

---

### 4. Générer le CRD

```bash
make generate
make manifests
```

---

### 5. Implémenter le controller

Dans `controllers/website_controller.go` :

Le `Reconcile` est déclenché à chaque événement (création/màj/suppression d'une `Website`). Tu peux y coder ta logique :

```go
func (r *WebsiteReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    var website webv1.Website
    if err := r.Get(ctx, req.NamespacedName, &website); err != nil {
        if apierrors.IsNotFound(err) {
            return ctrl.Result{}, nil
        }
        return ctrl.Result{}, err
    }

    // Exemple : mettre à jour le status
    website.Status.Available = true // à calculer
    err := r.Status().Update(ctx, &website)
    if err != nil {
        return ctrl.Result{}, err
    }

    return ctrl.Result{}, nil
}
```

---

### 6. Configurer le controller

Toujours dans `website_controller.go` :

```go
func (r *WebsiteReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&webv1.Website{}).
        Complete(r)
}
```

---

### 7. Déployer sur ton cluster

1. Construis l'image :

   ```bash
   make docker-build docker-push IMG=<ton-image>
   ```

2. Déploie :

   ```bash
   make deploy IMG=<ton-image>
   ```

---

### 8. Tester avec une ressource Website

Crée un fichier `website.yaml` :

```yaml
apiVersion: web.example.com/v1
kind: Website
metadata:
  name: my-site
spec:
  url: "https://example.com"
```

Et applique :

```bash
kubectl apply -f website.yaml
```

---

## 🧪 Pour aller plus loin

* Ajouter des **finalizers**
* Utiliser des **conditions** dans le `status`
* Générer des **Pods**, **Services**, etc., depuis le controller
* Ajouter des tests (`make test`)
* Générer des mocks avec `mockgen` si besoin

---

Souhaites-tu un **exemple concret** de controller qui crée un Pod

Parfait, créons un **controller avec Kubebuilder** qui observe une ressource personnalisée `Website` et, pour chaque `Website`, crée un Pod qui sert un site statique (ex: `nginx` avec une config simple).

---

## 🏗️ Objectif

* CRD : `Website` avec un champ `url`
* Controller : crée un Pod nommé `website-<name>` dans le même namespace
* Si la ressource est supprimée → le Pod est automatiquement supprimé (grâce à l'owner reference)

---

## ✅ Étapes détaillées

### 1. Initialise un projet Kubebuilder

```bash
kubebuilder init --domain example.com --repo github.com/ton_user/website-operator
```

### 2. Crée l’API `Website`

```bash
kubebuilder create api --group web --version v1 --kind Website
```

Dis **"yes"** à la génération du controller.

---

### 3. Modifie le CRD (`api/v1/website_types.go`)

```go
type WebsiteSpec struct {
    URL string `json:"url"`
}

type WebsiteStatus struct {
    PodName string `json:"podName,omitempty"`
}
```

Ajoute les markers si tu veux :

```go
// +kubebuilder:validation:Required
// +kubebuilder:validation:Format=uri
```

Puis regénère :

```bash
make generate
make manifests
```

---

### 4. Implémente le controller (`controllers/website_controller.go`)

```go
func (r *WebsiteReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    log := log.FromContext(ctx)

    var website webv1.Website
    if err := r.Get(ctx, req.NamespacedName, &website); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    podName := "website-" + website.Name

    // Vérifie si le Pod existe déjà
    var pod corev1.Pod
    err := r.Get(ctx, types.NamespacedName{Name: podName, Namespace: website.Namespace}, &pod)
    if err != nil && apierrors.IsNotFound(err) {
        // Crée le Pod
        newPod := corev1.Pod{
            ObjectMeta: metav1.ObjectMeta{
                Name:      podName,
                Namespace: website.Namespace,
                Labels: map[string]string{
                    "app": "website",
                },
                OwnerReferences: []metav1.OwnerReference{
                    *metav1.NewControllerRef(&website, schema.GroupVersionKind{
                        Group:   webv1.GroupVersion.Group,
                        Version: webv1.GroupVersion.Version,
                        Kind:    "Website",
                    }),
                },
            },
            Spec: corev1.PodSpec{
                Containers: []corev1.Container{
                    {
                        Name:  "nginx",
                        Image: "nginx:alpine",
                        Ports: []corev1.ContainerPort{
                            {ContainerPort: 80},
                        },
                    },
                },
            },
        }

        if err := r.Create(ctx, &newPod); err != nil {
            log.Error(err, "unable to create Pod")
            return ctrl.Result{}, err
        }

        // Met à jour le status
        website.Status.PodName = newPod.Name
        if err := r.Status().Update(ctx, &website); err != nil {
            log.Error(err, "unable to update Website status")
            return ctrl.Result{}, err
        }

        log.Info("Pod created", "pod", newPod.Name)
    }

    return ctrl.Result{}, nil
}
```

---

### 5. SetupWithManager

```go
func (r *WebsiteReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&webv1.Website{}).
        Owns(&corev1.Pod{}).
        Complete(r)
}
```

---

### 6. Build & Deploy

```bash
make docker-build docker-push IMG=<ton-registry>/website-controller:latest
make deploy IMG=<ton-registry>/website-controller:latest
```

---

### 7. Crée une instance `Website`

```yaml
# website.yaml
apiVersion: web.example.com/v1
kind: Website
metadata:
  name: monsite
spec:
  url: "https://example.com"
```

```bash
kubectl apply -f website.yaml
```

---

### 8. Vérifie

```bash
kubectl get pods
kubectl describe website monsite
kubectl get pod website-monsite
```

Le Pod `website-monsite` devrait être créé automatiquement.

---

Souhaites-tu que je te **génère tous les fichiers prêts à copier** (CRD + controller complet + manifest d'exemple) ?

Voici un exemple complet prêt à copier : un controller `Website` qui crée un Pod nginx pour chaque instance de `Website`.

---

## 📁 Structure du projet

Tu auras les fichiers suivants :

```
.
├── api/v1/website_types.go
├── config/samples/web_v1_website.yaml
├── controllers/website_controller.go
```

---

## 🧩 1. Fichier `api/v1/website_types.go`

```go
package v1

import (
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// WebsiteSpec définit le champ `url` dans le spec
type WebsiteSpec struct {
    URL string `json:"url"`
}

// WebsiteStatus indique le nom du pod associé
type WebsiteStatus struct {
    PodName string `json:"podName,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
type Website struct {
    metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitempty"`

    Spec   WebsiteSpec   `json:"spec,omitempty"`
    Status WebsiteStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type WebsiteList struct {
    metav1.TypeMeta `json:",inline"`
    metav1.ListMeta `json:"metadata,omitempty"`
    Items           []Website `json:"items"`
}

func init() {
    SchemeBuilder.Register(&Website{}, &WebsiteList{})
}
```

---

## ⚙️ 2. Fichier `controllers/website_controller.go`

```go
package controllers

import (
    "context"
    "fmt"

    corev1 "k8s.io/api/core/v1"
    "k8s.io/apimachinery/pkg/api/errors"
    "k8s.io/apimachinery/pkg/runtime"
    "k8s.io/apimachinery/pkg/types"
    "k8s.io/apimachinery/pkg/util/intstr"
    ctrl "sigs.k8s.io/controller-runtime"
    "sigs.k8s.io/controller-runtime/pkg/client"
    "sigs.k8s.io/controller-runtime/pkg/log"

    webv1 "github.com/ton_user/website-operator/api/v1"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/apimachinery/pkg/runtime/schema"
)

type WebsiteReconciler struct {
    client.Client
    Scheme *runtime.Scheme
}

func (r *WebsiteReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    logger := log.FromContext(ctx)

    var website webv1.Website
    if err := r.Get(ctx, req.NamespacedName, &website); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    podName := fmt.Sprintf("website-%s", website.Name)

    var existingPod corev1.Pod
    err := r.Get(ctx, types.NamespacedName{Name: podName, Namespace: website.Namespace}, &existingPod)
    if err != nil && errors.IsNotFound(err) {
        pod := corev1.Pod{
            ObjectMeta: metav1.ObjectMeta{
                Name:      podName,
                Namespace: website.Namespace,
                Labels: map[string]string{
                    "app": "website",
                },
                OwnerReferences: []metav1.OwnerReference{
                    *metav1.NewControllerRef(&website, schema.GroupVersionKind{
                        Group:   webv1.GroupVersion.Group,
                        Version: webv1.GroupVersion.Version,
                        Kind:    "Website",
                    }),
                },
            },
            Spec: corev1.PodSpec{
                Containers: []corev1.Container{
                    {
                        Name:  "nginx",
                        Image: "nginx:alpine",
                        Ports: []corev1.ContainerPort{
                            {ContainerPort: 80, Protocol: corev1.ProtocolTCP},
                        },
                        ReadinessProbe: &corev1.Probe{
                            Handler: corev1.Handler{
                                HTTPGet: &corev1.HTTPGetAction{
                                    Path: "/",
                                    Port: intstr.FromInt(80),
                                },
                            },
                            InitialDelaySeconds: 5,
                            PeriodSeconds:       10,
                        },
                    },
                },
            },
        }

        if err := r.Create(ctx, &pod); err != nil {
            logger.Error(err, "Failed to create Pod")
            return ctrl.Result{}, err
        }

        website.Status.PodName = pod.Name
        if err := r.Status().Update(ctx, &website); err != nil {
            logger.Error(err, "Failed to update Website status")
            return ctrl.Result{}, err
        }

        logger.Info("Created Pod for Website", "pod", pod.Name)
    }

    return ctrl.Result{}, nil
}

func (r *WebsiteReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&webv1.Website{}).
        Owns(&corev1.Pod{}).
        Complete(r)
}
```

---

## 🧪 3. Exemple de ressource (`config/samples/web_v1_website.yaml`)

```yaml
apiVersion: web.example.com/v1
kind: Website
metadata:
  name: monsite
spec:
  url: "https://example.com"
```

---

## 🚀 Build et déploiement

```bash
# Regénérer les manifests
make generate
make manifests

# Build + push
make docker-build docker-push IMG=<ton-registry>/website-controller:latest

# Déploiement sur le cluster
make deploy IMG=<ton-registry>/website-controller:latest

# Appliquer un exemple
kubectl apply -f config/samples/web_v1_website.yaml
```

---

## ✅ Résultat attendu

```bash
kubectl get pods
# => pod "website-monsite" running

kubectl get website monsite -o yaml
# => status.podName: website-monsite
```

---


Parfait ! Voici **comment intégrer les fichiers** du ZIP dans un projet Kubebuilder déjà initialisé (que tu as peut-être créé avec `kubebuilder init` + `kubebuilder create api --group web --version v1 --kind Website`).

---

## ✅ Étapes pour intégrer les fichiers

### 1. 🗂️ Dézipper le fichier

```bash
unzip website-controller.zip
```

Cela crée :

```
website-controller/
├── api/v1/website_types.go
├── config/samples/web_v1_website.yaml
└── controllers/website_controller.go
```

---

### 2. 🏗️ Remplacer les fichiers dans ton projet Kubebuilder

Dans ton projet :

```bash
# Remplace les fichiers générés par ceux du ZIP

cp website-controller/api/v1/website_types.go your-project/api/v1/website_types.go
cp website-controller/controllers/website_controller.go your-project/controllers/website_controller.go
cp website-controller/config/samples/web_v1_website.yaml your-project/config/samples/web_v1_website.yaml
```

---

### 3. 🔃 Regénérer les fichiers du projet

Depuis la racine de ton projet Kubebuilder :

```bash
make generate
make manifests
```

Si tu n’as pas encore fait le `create api`, fais-le avant :

```bash
kubebuilder create api --group web --version v1 --kind Website
```

---

### 4. 🐳 Build et push de l'image

```bash
make docker-build docker-push IMG=<ton-registry>/website-controller:latest
```

---

### 5. 🚀 Déployer le controller

```bash
make deploy IMG=<ton-registry>/website-controller:latest
```

---

### 6. 📦 Créer une ressource `Website`

```bash
kubectl apply -f config/samples/web_v1_website.yaml
```

---

### 7. ✅ Vérification

```bash
kubectl get website
kubectl get pods
kubectl describe website monsite
```

Tu devrais voir un Pod `website-monsite` créé automatiquement.

---

Souhaites-tu que je t’aide à configurer le `Makefile` ou le `Dockerfile` aussi ?

Voici la nouvelle archive ZIP mise à jour contenant :

* ✅ Le controller complet
* 🐳 Un `Dockerfile` prêt à builder l’image
* 🛠️ Un `Makefile` complet compatible avec Kubebuilder

📦 [Télécharger `website-controller.zip`](sandbox:/mnt/data/website-controller.zip)

Tu peux maintenant :

```bash
make docker-build docker-push IMG=ton-registry/website-controller:latest
make deploy IMG=ton-registry/website-controller:latest
```

Souhaites-tu que je t’aide aussi à générer un `main.go` de base ou un `PROJECT` pour finaliser complètement le projet Kubebuilder ?

Ok, je prépare ça tout de suite !

Je crée un ZIP contenant uniquement le fichier `PROJECT` avec ce contenu :

```yaml
domain: example.com
repo: github.com/ton_user/website-operator
version: 3

projectName: website-operator

resources:
- group: web.example.com
  version: v1
  kind: Website
```

Je te l’envoie dans une archive.
Un instant...


Voilà le ZIP avec le fichier `PROJECT` prêt à l’emploi :

📦 [Télécharger `project.zip`](sandbox:/mnt/data/project.zip)

