
-> Kubernetes : shell interactif <-


<br>


* parallèle avec docker : 
		- run : lancement d'un deployement en ligne de commande (lancera un pod)
		- exec : permet d'éxécuter une commande dans un pod ou se connecter en bash

<br>

* lancement de 2 pods :

```shell
kubectl run myshell -it --image busybox -- sh

kubectl run anothershell -it --image busybox -- sh
```
-----------------------------------------------------------------------------------------------

-> Que s'est-il passé ? <-


<br>

* consulter les conteneurs docker :

```shell
docker ps | grep "myshell\|another"
```

<br>

* consulter les images docker :

```shell
docker images | grep busybox
```

<br>

* supprimer pods

```shell
kubectl delete deployment myshell

kubectl delete deployment anothershell
```

<br>

* possiblité d'utiliser --rm :

```shell
kubectl run --rm -it myshell --image busybox -- sh
```
