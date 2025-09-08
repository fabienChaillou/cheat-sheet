
-> Kubernetes : recueillir de l'information <-


<br>

* liste des noeuds et leurs états:

```shell
kubectl get nodes # -o wide plus de verbosite
kubectl describe nodes kubmaster
```

<br>

* les composants

```shell
kubectl get componentstatuses
kubectl get daemonsets -n kube-system # fonctionne en arrière plan
```

---------------------------------------------------

-> Pods et services <-

<br>

* liste des pods

```shell
kubectl get pods --all-namespaces ## -A
```

<br>

* liste des services

```shell
kubectl get services
```

<br>

* lister les dépoiements

```shell
kubectl get deploy
```

<br>

* pour tout lister

```shell
kubectl get all
```

<br>

* options récurrentes

```shell
-o wide : plus d'infos

-n kube-system : affichage des infos du système (namespace système)
```

----------------------------------------------------------------------------


-> Kubernetes : logs, events et describe <-


<br>

* describe : afficher la configuration

```shell
kubectl describe nodes

kubectl describe pods nginx...

kubectl describe service nginx 

kubectl describe deploy nginx
```

<br>

* logs : pour afficher les logs de chaque pods

```shell
kubectl logs nginx... ## fonctionne uniquement sur les pods
kubectl logs -f nginx... ## forward
```

<br>

* events : lister les évènements liés aux pods

```shell
kubectl get events nginx...
```
