Un **StatefulSet** en Kubernetes est un type de **workload controller** utilisé pour déployer et gérer des **applications avec état** (stateful), c’est-à-dire des applications qui nécessitent :

* une **identité réseau stable** (nom DNS fixe),
* un **stockage persistant stable**,
* et souvent un **ordre de déploiement, de mise à jour ou de suppression**.

Il est particulièrement adapté pour des bases de données distribuées (comme Cassandra, MongoDB, etc.), des clusters de messagerie (comme Kafka, RabbitMQ) ou des caches (Redis avec persistance, etc.).

---

### 🔧 Composants clés de StatefulSet

1. **Nom stable pour les Pods :**

   * Les Pods créés par un StatefulSet ont un nom prévisible : `nom-statefulset-0`, `nom-statefulset-1`, etc.
   * Cela permet aux autres Pods ou services de les retrouver de manière fiable.

2. **Volume persistant unique :**

   * Chaque Pod a son propre **PersistentVolumeClaim** (PVC).
   * Même si le Pod est redémarré ou replanifié sur un autre nœud, il garde le même stockage.

3. **Ordre de gestion :**

   * **Création** : Les Pods sont créés **un par un**, dans l’ordre (`0` → `N`).
   * **Suppression** : Ils sont supprimés **dans l’ordre inverse** (`N` → `0`).
   * **Mise à jour** : Se fait **séquentiellement**, un Pod à la fois.

---

### 🧠 Exemple minimal de StatefulSet

```yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: web
spec:
  serviceName: "web"
  replicas: 3
  selector:
    matchLabels:
      app: web
  template:
    metadata:
      labels:
        app: web
    spec:
      containers:
      - name: nginx
        image: nginx
        volumeMounts:
        - name: www
          mountPath: /usr/share/nginx/html
  volumeClaimTemplates:
  - metadata:
      name: www
    spec:
      accessModes: ["ReadWriteOnce"]
      resources:
        requests:
          storage: 1Gi
```

👉 Ici, chaque Pod `web-0`, `web-1`, `web-2` aura son propre volume nommé `www-web-0`, etc.

---

### 🆚 StatefulSet vs Deployment

| Fonction                 | Deployment                                    | StatefulSet                                |
| ------------------------ | --------------------------------------------- | ------------------------------------------ |
| Noms des Pods            | Dynamiques                                    | Statiques (indexés)                        |
| Volumes persistants      | Partagés ou non persistants                   | Uniques et persistants                     |
| Ordre de démarrage/arrêt | Indifférent                                   | Séquentiel                                 |
| Utilisation typique      | Applications stateless (API, frontends, etc.) | Applications stateful (DBs, brokers, etc.) |

---

### 🧩 Services associés

Un **Headless Service** (avec `clusterIP: None`) est souvent utilisé avec un StatefulSet pour donner à chaque Pod un DNS stable comme :

```
web-0.web.default.svc.cluster.local
```

Cela permet aux Pods de se joindre entre eux sans perdre leur identité réseau.

---

### ✅ À retenir

Utilise `StatefulSet` quand :

* tu dois gérer des Pods avec **identité fixe** (nom, stockage),
* tu as besoin d’un **volume unique par instance**,
* ton application est sensible à l’ordre de démarrage/mise à jour.
