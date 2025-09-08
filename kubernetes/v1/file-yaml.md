# Kubernetes : yaml, les fichiers descriptifs

<br>

## Pourquoi passer par les fichiers de conf ?


<br>

* la cli c'est bien en abuser ça craint...

* un fichier est préférable car les configurations sont souvent complexes 

* c'est aussi un moyen de sauvegarder les déploiements (versionner, gitter...)


<br>

## Génération des fichiers par la CLI


<br>

* génération d'un yaml à partir d'un déploiement existant

```shell
kubectl create deploy monnginx --image nginx:latest
kubectl get deploy monnginx -o yaml > mondeploy.yaml 
```

<br>

* génération du service en yaml

```shell
kubectl create service nodeport monnginx --tcp=8080:80
kubectl get service monnginx -o yaml > monservice.yaml
```

---------------------------------------------------------------------------------------


# Kubernetes : lancement des fichiers deploy et services 


<br>

* création et lancement du déploiement (lancement) :

```shell
kubectl apply -f mondeploy.yml
```

* création et lancement du service :

```shell
kubectl apply -f monservice.yml
```

<br>

## Orchestrer un déploiement

* Astuce : concatener les 2 fichiers :

```shell
cat mondeploy.yaml monservices.yaml >appli.yaml
```

Rq : séparer par "---" les ressrouces (kind)

