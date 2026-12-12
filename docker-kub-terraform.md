# Aide-mémoire Docker, Kubernetes et Terraform

Dec 12, 2026 · @fagood

## Docker : concepts

| Concept | Définition | Usage |
| --- | --- | --- |
| Image | Modèle en lecture seule, empilé en couches, contenant l'app et ses dépendances | Base immuable qu'on construit une fois et déploie partout |
| Conteneur | Instance en exécution d'une image, isolée par namespaces et cgroups | Lancer un process applicatif isolé et jetable |
| Dockerfile | Recette texte décrivant la construction d'une image (`FROM`, `RUN`, `COPY`, `CMD`…) | Rendre le build reproductible et versionné |
| Couche (layer) | Diff de système de fichiers produit par une instruction du Dockerfile | Mise en cache du build ; ordonner les instructions de la moins à la plus changeante |
| Multi-stage build | Plusieurs `FROM` dans un Dockerfile, on ne copie que l'artefact final | Images légères (ex. binaire Go dans `scratch` ou `distroless`) |
| Registry | Serveur qui stocke et distribue les images (Docker Hub, GHCR, ECR…) | `push` après le build, `pull` au déploiement |
| Tag / digest | Tag = étiquette mobile (`app:1.2`) ; digest = empreinte immuable (`@sha256:…`) | Tag pour la lisibilité, digest pour garantir la version exacte |
| Volume | Stockage persistant géré par Docker, hors du cycle de vie du conteneur | Données de base, fichiers à conserver |
| Bind mount | Dossier de l'hôte monté dans le conteneur | Dev local : code source synchronisé |
| Réseau | Pont (`bridge`), `host`, `none` ou réseau utilisateur avec DNS interne | Faire communiquer les conteneurs par leur nom |
| Publication de port | Mapping port hôte → port conteneur (`-p 8080:80`) | Exposer un service hors de Docker |
| Docker Compose | Fichier YAML décrivant plusieurs services, réseaux et volumes | Lancer une stack locale (app + DB + cache) en une commande |
| ENTRYPOINT / CMD | Commande lancée au démarrage ; CMD fournit les arguments par défaut | Définir le process principal (PID 1) |
| Healthcheck | Commande périodique qui déclare le conteneur sain ou non | Attendre qu'un service soit prêt, redémarrage auto |

## Docker : commandes

| Besoin | Commande |
| --- | --- |
| Construire une image | `docker build -t app:1.0 .` · `docker build -f Dockerfile.prod -t app .` |
| Build multi-plateforme | `docker buildx build --platform linux/amd64,linux/arm64 -t repo/app:1.0 --push .` |
| Lister les images | `docker images` |
| Historique des couches | `docker history app:1.0` |
| Tagger / pousser / tirer | `docker tag app:1.0 repo/app:1.0` · `docker push repo/app:1.0` · `docker pull repo/app:1.0` |
| Lancer un conteneur | `docker run -d --name web -p 8080:80 -e ENV=dev -v data:/data app:1.0` |
| Lancer jetable et interactif | `docker run --rm -it alpine sh` |
| Conteneurs actifs / tous | `docker ps` · `docker ps -a` |
| Logs | `docker logs -f --tail 100 web` |
| Shell dans un conteneur | `docker exec -it web sh` |
| Inspecter (config, IP, montages) | `docker inspect web` |
| Ressources consommées | `docker stats` |
| Arrêter / supprimer | `docker stop web` · `docker rm web` · `docker rmi app:1.0` |
| Copier des fichiers | `docker cp web:/app/log.txt .` |
| Volumes / réseaux | `docker volume ls` · `docker network ls` · `docker network create mynet` |
| Espace et nettoyage | `docker system df` · `docker system prune` (`-a --volumes` pour tout) |
| Compose : démarrer / arrêter | `docker compose up -d` · `docker compose down` (`-v` supprime les volumes) |
| Compose : état et logs | `docker compose ps` · `docker compose logs -f api` |
| Compose : rebuild | `docker compose up -d --build` |
| Compose : config résolue | `docker compose config` |

## Kubernetes : concepts

| Concept | Définition | Usage |
| --- | --- | --- |
| Cluster | Ensemble de nœuds pilotés par un control plane (API server, etcd, scheduler, controllers) | Plateforme d'exécution des workloads |
| Nœud (node) | Machine (VM ou physique) qui exécute les pods via le kubelet | Capacité de calcul du cluster |
| Namespace | Partition logique des ressources du cluster | Séparer équipes ou environnements, appliquer quotas et droits |
| Pod | Plus petite unité déployable : un ou plusieurs conteneurs partageant réseau et volumes | Exécuter une instance de l'application |
| Deployment | Gère des ReplicaSets pour maintenir N pods identiques et faire des rolling updates | Applications stateless |
| ReplicaSet | Garantit qu'un nombre donné de pods tourne | Géré par le Deployment, rarement manipulé directement |
| StatefulSet | Comme un Deployment, avec identité stable et volume dédié par pod | Bases de données, clusters ordonnés |
| DaemonSet | Un pod par nœud | Agents de logs, monitoring, réseau |
| Job / CronJob | Pod qui s'exécute jusqu'à complétion, une fois ou planifié | Migrations, batchs, tâches périodiques |
| Service | Adresse et nom DNS stables devant un ensemble de pods (ClusterIP, NodePort, LoadBalancer) | Découverte de services et répartition de charge |
| Ingress / Gateway API | Règles de routage HTTP(S) externes vers des Services, appliquées par un contrôleur | Exposer des apps par nom d'hôte ou chemin, TLS |
| ConfigMap | Configuration non sensible en clé/valeur | Variables d'environnement, fichiers de config |
| Secret | Donnée sensible (encodée base64, chiffrable au repos) | Mots de passe, tokens, certificats |
| PersistentVolume / PVC | PV = stockage réel ; PVC = demande de stockage par un pod | Données persistantes |
| StorageClass | Type de stockage provisionné dynamiquement | Créer les PV automatiquement à la demande |
| Labels / selectors | Paires clé/valeur sur les objets, et filtres qui les ciblent | Relier Services et Deployments aux pods |
| Probes | liveness (redémarrer), readiness (recevoir du trafic), startup (démarrage lent) | Santé et disponibilité des pods |
| Requests / limits | Ressources CPU/mémoire réservées et plafonnées | Placement par le scheduler, éviter les OOMKilled |
| HPA | Horizontal Pod Autoscaler : ajuste le nombre de réplicas selon une métrique | Scaling automatique |
| RBAC | Roles / ClusterRoles liés à des utilisateurs ou ServiceAccounts | Contrôle d'accès à l'API |
| ServiceAccount | Identité d'un pod auprès de l'API Kubernetes | Droits des applications |
| NetworkPolicy | Règles de trafic autorisé entre pods | Isolation réseau |
| Context (kubeconfig) | Couple cluster + utilisateur + namespace dans `~/.kube/config` | Basculer entre clusters |
| Helm | Gestionnaire de paquets : charts templatés + values | Déployer et versionner des applications complètes |
| Operator / CRD | Ressource personnalisée et contrôleur qui la gère | Automatiser des logiciels complexes (bases, certs…) |

## Kubernetes : commandes kubectl

Astuce : `alias k=kubectl`. Ajoute `-n <ns>` pour cibler un namespace, `-A` pour tous.

| Besoin | Commande |
| --- | --- |
| Contextes et cluster courant | `kubectl config get-contexts` · `kubectl config use-context <ctx>` |
| Namespace par défaut | `kubectl config set-context --current --namespace=<ns>` |
| Infos cluster / nœuds | `kubectl cluster-info` · `kubectl get nodes -o wide` |
| Lister des ressources | `kubectl get pods,svc,deploy -n <ns>` · `kubectl get all -A` |
| Filtrer par label | `kubectl get pods -l app=api` |
| Détail et événements | `kubectl describe pod <pod>` |
| Événements récents | `kubectl get events --sort-by=.lastTimestamp` |
| YAML d'un objet | `kubectl get deploy api -o yaml` |
| Documentation d'un champ | `kubectl explain deployment.spec.strategy` |
| Appliquer / supprimer un manifeste | `kubectl apply -f k8s/` · `kubectl delete -f k8s/` |
| Voir ce qui changerait | `kubectl diff -f k8s/` |
| Générer un manifeste sans créer | `kubectl create deploy api --image=app:1.0 --dry-run=client -o yaml` |
| Logs | `kubectl logs -f <pod>` · `-c <conteneur>` · `--previous` (avant crash) · `kubectl logs -l app=api` |
| Shell dans un pod | `kubectl exec -it <pod> -- sh` |
| Pod de debug | `kubectl run tmp --rm -it --image=nicolaka/netshoot -- bash` · `kubectl debug -it <pod> --image=busybox` |
| Accès local à un service | `kubectl port-forward svc/api 8080:80` |
| Copier des fichiers | `kubectl cp <pod>:/tmp/dump.sql ./dump.sql` |
| Scaler | `kubectl scale deploy api --replicas=3` |
| Changer d'image | `kubectl set image deploy/api api=app:1.1` |
| Suivi / historique / rollback | `kubectl rollout status deploy/api` · `kubectl rollout history deploy/api` · `kubectl rollout undo deploy/api` |
| Redémarrer les pods | `kubectl rollout restart deploy/api` |
| Consommation CPU / mémoire | `kubectl top nodes` · `kubectl top pods` |
| Endpoints d'un service | `kubectl get endpointslices -l kubernetes.io/service-name=api` |
| Droits | `kubectl auth can-i create pods --as=system:serviceaccount:<ns>:<sa>` |
| Lire un secret | `kubectl get secret db -o jsonpath='{.data.password}' \| base64 -d` |
| Maintenance d'un nœud | `kubectl cordon <node>` · `kubectl drain <node> --ignore-daemonsets` · `kubectl uncordon <node>` |
| Helm | `helm repo add` · `helm install <rel> <chart> -f values.yaml` · `helm upgrade --install` · `helm list -A` · `helm rollback <rel> 1` · `helm template` |

États de pod à reconnaître : `Pending` (pas de place ou PVC non lié), `CrashLoopBackOff` (le process plante : voir `logs --previous`), `ImagePullBackOff` (image ou droits registry), `OOMKilled` (limite mémoire).

## Terraform : concepts

| Concept | Définition | Usage |
| --- | --- | --- |
| Provider | Plugin qui traduit le HCL en appels d'API (aws, google, kubernetes, helm…) | Choisir la plateforme gérée et ses identifiants |
| Resource | Objet d'infrastructure géré par Terraform (`resource "aws_s3_bucket" "logs"`) | Créer, modifier, détruire de l'infra |
| Data source | Lecture d'un objet existant non géré (`data "aws_vpc" "main"`) | Référencer de l'infra créée ailleurs |
| Variable | Entrée paramétrable d'une configuration ou d'un module (`variable`, `.tfvars`, `TF_VAR_x`) | Réutiliser le code entre environnements |
| Output | Valeur exposée après l'apply | Passer des infos à un autre module ou à la CI |
| Locals | Valeurs calculées internes à un module | Éviter la répétition d'expressions |
| Module | Dossier de fichiers `.tf` réutilisable, appelé avec `module "x" { source = … }` | Factoriser et standardiser des briques d'infra |
| State | Fichier (`terraform.tfstate`) qui lie le code aux ressources réelles | Base de calcul du plan ; ne jamais l'éditer à la main |
| Backend | Emplacement du state (local, S3, GCS, azurerm, Terraform Cloud…) | State partagé et sécurisé pour l'équipe |
| State locking | Verrou posé pendant une opération | Empêcher deux apply simultanés |
| Plan | Différence calculée entre code, state et réalité | Relire les changements avant de les appliquer |
| Apply | Exécution du plan | Converger l'infra vers le code |
| Drift | Écart entre l'infra réelle et le state (modif manuelle) | Détecté au `plan` / `plan -refresh-only` |
| Workspace | Plusieurs states pour une même configuration | Séparer des environnements simples (beaucoup préfèrent un dossier par env) |
| Lock file | `.terraform.lock.hcl` : versions et hash des providers | À committer pour des builds reproductibles |
| count / for\_each | Créer plusieurs instances d'une ressource | `for_each` (par clé) est plus stable que `count` (par index) |
| depends\_on | Dépendance explicite entre ressources | Quand Terraform ne peut pas la déduire des références |
| lifecycle | `prevent_destroy`, `create_before_destroy`, `ignore_changes` | Protéger ou ajuster le cycle de vie d'une ressource |
| Import | Rattacher au state une ressource existante (`import` block ou commande) | Reprendre de l'infra créée à la main |
| moved block | Déclarer qu'une ressource a changé d'adresse | Refactorer sans détruire/recréer |
| Sensitive | Marque une variable ou un output comme secret | Masquer la valeur dans la sortie (reste en clair dans le state) |

## Terraform : commandes

Cycle de base : `init` → `fmt` / `validate` → `plan` → `apply`.

| Besoin | Commande |
| --- | --- |
| Initialiser (providers, modules, backend) | `terraform init` · `terraform init -upgrade` · `terraform init -reconfigure` |
| Migrer le state vers un nouveau backend | `terraform init -migrate-state` |
| Formater le code | `terraform fmt -recursive` · `terraform fmt -check` (CI) |
| Valider la syntaxe | `terraform validate` |
| Voir les changements | `terraform plan` · `terraform plan -var-file=prod.tfvars` |
| Sauver puis appliquer un plan | `terraform plan -out=tfplan` · `terraform apply tfplan` |
| Appliquer | `terraform apply` · `terraform apply -auto-approve` (CI uniquement) |
| Cibler une ressource (exceptionnel) | `terraform plan -target=module.vpc` |
| Forcer le remplacement | `terraform apply -replace=aws_instance.web` |
| Détecter le drift sans rien changer | `terraform plan -refresh-only` |
| Détruire | `terraform destroy` · `terraform plan -destroy` (prévisualiser) |
| Lister les ressources du state | `terraform state list` |
| Détail d'une ressource | `terraform state show aws_s3_bucket.logs` |
| Renommer / déplacer dans le state | `terraform state mv <ancienne> <nouvelle>` (ou un bloc `moved`) |
| Oublier une ressource sans la détruire | `terraform state rm <adresse>` (ou un bloc `removed`) |
| Importer l'existant | `terraform import aws_s3_bucket.logs my-bucket` (ou un bloc `import`) |
| Télécharger le state distant | `terraform state pull > state.json` |
| Lever un verrou bloqué | `terraform force-unlock <LOCK_ID>` |
| Lire les outputs | `terraform output` · `terraform output -json` · `terraform output -raw db_url` |
| Tester une expression | `terraform console` |
| Afficher un plan sauvegardé | `terraform show tfplan` · `terraform show -json tfplan \| jq` |
| Providers utilisés | `terraform providers` · `terraform version` |
| Graphe des dépendances | `terraform graph \| dot -Tsvg > graph.svg` |
| Workspaces | `terraform workspace list` · `terraform workspace new staging` · `terraform workspace select staging` |
| Logs de debug | `TF_LOG=DEBUG terraform plan` · `TF_LOG_PATH=./tf.log` |
| Tests natifs | `terraform test` |
