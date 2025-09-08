Un **operator Kubernetes** est un contrôleur personnalisé (custom controller) qui étend les fonctionnalités de Kubernetes pour gérer des applications complexes. Il repose souvent sur les **CustomResourceDefinitions (CRD)** et un contrôleur qui surveille ces ressources et agit en conséquence.

Voici un **exemple minimal d'Operator Kubernetes** en Go, utilisant [Kubebuilder](https://book.kubebuilder.io/), qui gère une ressource personnalisée `AppDeployment`. L'operator crée un Deployment Kubernetes lorsque cette ressource est créée.

---

### 🌱 1. Définir une ressource personnalisée (CRD)

Fichier : `api/v1/appdeployment_types.go`

```go
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// AppDeploymentSpec définit les champs souhaités
type AppDeploymentSpec struct {
	Image string `json:"image"`
	Replicas int32 `json:"replicas"`
}

// AppDeploymentStatus peut contenir les informations d'état
type AppDeploymentStatus struct {
	AvailableReplicas int32 `json:"availableReplicas"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

type AppDeployment struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AppDeploymentSpec   `json:"spec,omitempty"`
	Status AppDeploymentStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

type AppDeploymentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AppDeployment `json:"items"`
}

func init() {
	SchemeBuilder.Register(&AppDeployment{}, &AppDeploymentList{})
}
```

---

### ⚙️ 2. Contrôleur : logiques de synchronisation

Fichier : `controllers/appdeployment_controller.go`

```go
package controllers

import (
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"k8s.io/apimachinery/pkg/types"

	"context"
	"k8s.io/apimachinery/pkg/api/errors"

	myappv1 "example.com/operator/api/v1"
)

type AppDeploymentReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func (r *AppDeploymentReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var app myappv1.AppDeployment
	if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	deploy := &appsv1.Deployment{}
	err := r.Get(ctx, types.NamespacedName{Name: app.Name, Namespace: app.Namespace}, deploy)
	if err != nil && errors.IsNotFound(err) {
		deploy = &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      app.Name,
				Namespace: app.Namespace,
			},
			Spec: appsv1.DeploymentSpec{
				Replicas: &app.Spec.Replicas,
				Selector: &metav1.LabelSelector{
					MatchLabels: map[string]string{"app": app.Name},
				},
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{
						Labels: map[string]string{"app": app.Name},
					},
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{{
							Name:  "app",
							Image: app.Spec.Image,
						}},
					},
				},
			},
		}
		if err := r.Create(ctx, deploy); err != nil {
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

func (r *AppDeploymentReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&myappv1.AppDeployment{}).
		Owns(&appsv1.Deployment{}).
		Complete(r)
}
```

---

### 🏗️ 3. Génération et déploiement

```bash
# Installer Kubebuilder si ce n'est pas fait
go install sigs.k8s.io/kubebuilder/cmd/kubebuilder@latest

# Créer le CRD
make install

# Compiler le manager
make build

# Lancer le controller en local (ou dockeriser et déployer dans le cluster)
make run
```

---

### 📄 Exemple de YAML pour créer une ressource

```yaml
apiVersion: myapp.example.com/v1
kind: AppDeployment
metadata:
  name: myapp
spec:
  image: nginx:1.21
  replicas: 2
```

---

Parfait. Voici un exemple d'**Operator Kubernetes** qui gère automatiquement des **certificats SSL (TLS)** pour une application. L’idée est d’observer une ressource personnalisée `Website`, et lorsqu’une ressource est créée, l’Operator :

1. Génère un certificat auto-signé (ou demande un certificat via un outil comme cert-manager).
2. Crée un `Secret` Kubernetes contenant le certificat TLS.
3. Monte ce `Secret` dans un Ingress (ou une autre ressource) pour activer HTTPS.

---

## 🌐 Exemple : Operator `Website` avec gestion TLS (auto-signé)

On va faire simple : un Operator qui :

* Observe un `Website`
* Crée un `Secret` TLS
* Crée un `Ingress` avec TLS activé

---

### 📁 CRD : `Website`

```go
type WebsiteSpec struct {
	Domain string `json:"domain"`
}

type WebsiteStatus struct {
	TLSSecretName string `json:"tlsSecretName,omitempty"`
}
```

Exemple YAML :

```yaml
apiVersion: web.example.com/v1
kind: Website
metadata:
  name: mysite
spec:
  domain: mysite.local
```

---

### 🔐 Génération d’un certificat TLS (auto-signé)

Utilisation de Go pour générer un certificat auto-signé :

```go
import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"time"
	"math/big"
)

// GenerateSelfSignedCert génère une paire clé/cert TLS auto-signée
func GenerateSelfSignedCert(domain string) (certPEM, keyPEM []byte, err error) {
	priv, _ := rsa.GenerateKey(rand.Reader, 2048)

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName: domain,
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{domain},
	}

	certDER, _ := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)

	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)})
	return certPEM, keyPEM, nil
}
```

---

### 🔁 Contrôleur : Création du `Secret` TLS et de l’`Ingress`

```go
import (
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
)

// Dans la fonction Reconcile
cert, key, _ := GenerateSelfSignedCert(website.Spec.Domain)

secret := &corev1.Secret{
	ObjectMeta: metav1.ObjectMeta{
		Name:      website.Name + "-tls",
		Namespace: website.Namespace,
	},
	Type: corev1.SecretTypeTLS,
	Data: map[string][]byte{
		"tls.crt": cert,
		"tls.key": key,
	},
}
_ = r.Create(ctx, secret)

ing := &networkingv1.Ingress{
	ObjectMeta: metav1.ObjectMeta{
		Name:      website.Name + "-ingress",
		Namespace: website.Namespace,
	},
	Spec: networkingv1.IngressSpec{
		TLS: []networkingv1.IngressTLS{{
			Hosts:      []string{website.Spec.Domain},
			SecretName: secret.Name,
		}},
		Rules: []networkingv1.IngressRule{{
			Host: website.Spec.Domain,
			IngressRuleValue: networkingv1.IngressRuleValue{
				HTTP: &networkingv1.HTTPIngressRuleValue{
					Paths: []networkingv1.HTTPIngressPath{{
						Path: "/",
						Backend: networkingv1.IngressBackend{
							Service: &networkingv1.IngressServiceBackend{
								Name: "myservice", // à adapter
								Port: networkingv1.ServiceBackendPort{Number: 80},
							},
						},
					}},
				},
			},
		}},
	},
}
_ = r.Create(ctx, ing)
```

---

## 🚀 Alternative : Intégration avec **cert-manager**

Plutôt que générer les certificats dans Go, tu peux :

1. Créer une ressource `Certificate` du CRD cert-manager :
2. cert-manager obtient le cert (via ACME / Let's Encrypt)
3. Tu références le secret dans un Ingress comme ci-dessus

Exemple de ressource cert-manager :

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: mysite-cert
spec:
  secretName: mysite-tls
  dnsNames:
  - mysite.local
  issuerRef:
    name: selfsigned-cluster-issuer
    kind: ClusterIssuer
```

---

## 🧩 Conclusion

Tu peux :

* Gérer toi-même la génération (via Go, comme ci-dessus)
* Ou déléguer à `cert-manager` et l’intégrer dans ton operator

Souhaites-tu que je te fournisse un **repo Git complet** prêt à cloner avec ce controller 


Voici un **repository complet prêt à cloner** qui illustre la gestion des certificats TLS dans un Operator Kubernetes (avec CRD, contrôleur, et intégration avec cert-manager) :

---

## 🚀 Exemple complet : [gardener/cert-management](https://github.com/gardener/cert-management)

* Il s’agit d’un **operator Go/Kubebuilder** qui automatise le cycle de vie des certificats TLS, incluant la génération via ACME (Let's Encrypt) ou issuers existants, le renouvellement, et la synchronisation multi‑cluster ([GitHub][1]).
* Le repo inclut : CRD (`Certificate`, `Issuer`), contrôleurs, exemples, Makefile, Dockerfile, tests, charts Helm, etc. .
* C’est un très bon modèle si tu veux un operator béton, prêt pour la production, conçu autour de Cert-Manager.

---

### 📄 Structure clé du repo :

```
.
├── cmd/
├── charts/cert‑management/
├── pkg/
├── examples/
├── controllers/
├── Makefile
├── Dockerfile
└── README.md
```

* `cmd/` : point d’entrée du controller
* `controllers/` : logique Reconcile, gestion des CRD TLS
* `charts/` : installation via Helm
* `examples/` : manifestes YAML pour Issuer, Certificate
* CI/CD intégrée, tests, etc.

---

## 🔧 Pour l’expérimenter

```bash
git clone https://github.com/gardener/cert-management.git
cd cert-management
make install      # installe les CRD dans ton cluster
make docker-build # génère l’image
make deploy       # déploie l’opérateur sur le cluster
kubectl apply -f examples/20-issuer-staging.yaml
kubectl apply -f examples/30-certificate.yaml
```

Ce workflow montre :

1. Création d’un `Issuer` (ACME ou SelfSigned).
2. Création d’un `Certificate` lié.
3. Le controller orchestre la génération, le stockage dans un `Secret`, et le renouvellement automatique.

---

## 📚 À partir de ce repo, tu peux :

* Ajouter ta propre CRD “Website” avec `domain`, gérer `Ingress` + `Secret TLS`.
* Étendre/Reparamétrer la logique de renouvellement, validation, etc.
* Intégrer des webhooks, tests, addons spécifiques (multi-tenant, sync…).

---

## ✅ Alternatives plus simples

* [leovct/kube-operator-tutorial](https://github.com/leovct/kube-operator-tutorial) : utile comme point de départ pour un operator simple. Mais **ne gère pas TLS** directement. ([GitHub][2], [GitHub][3], [cert-manager][4], [GitHub][5])
* [cert-manager](https://github.com/cert-manager/cert-manager) lui-même n’est pas un démonset, mais un operator très complet dédié TLS ([GitHub][6]).

---

## 📌 En résumé

Si tu veux un **template d’operator production-ready** qui gère TLS, clonable et extensible — **gardener/cert-management** est un excellent choix 💡. Il te permet de partir d’une base robuste pour :

* Gérer des certificats TLS
* Déclencher via CRD
* Installer via Helm ou manifests
* Profiter de tests & CI

Veux-tu que je t’aide à adapter ce repo pour qu’il crée aussi un `Ingress` avec ton CRD `Website` ? Je peux t’indiquer les fichiers précis du CRD, controller, et un exemple YAML.

[1]: https://github.com/gardener/cert-management?utm_source=chatgpt.com "gardener/cert-management: Manages TLS certificates in ... - GitHub"
[2]: https://github.com/feloy/operator-kubebuilder-v1.0.0?utm_source=chatgpt.com "feloy/operator-kubebuilder-v1.0.0: A sample CDN cluster ... - GitHub"
[3]: https://github.com/YashPimple/Kubebuilder-Operator/?utm_source=chatgpt.com "YashPimple/Kubebuilder-Operator - GitHub"
[4]: https://cert-manager.io/v1.1-docs/installation/kubernetes/?utm_source=chatgpt.com "Kubernetes - cert-manager Documentation"
[5]: https://github.com/leovct/kube-operator-tutorial?utm_source=chatgpt.com "leovct/kube-operator-tutorial: 🛠️ Build a Kubernetes ... - GitHub"
[6]: https://github.com/cert-manager/cert-manager?utm_source=chatgpt.com "cert-manager/cert-manager: Automatically provision and ... - GitHub"
