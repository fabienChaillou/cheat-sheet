-> Kubernetes : scaling <-

<br>

* scaling : création de même instance du me service
		- supporter la charge principalement

* CLI : pour de la démo

```shell
kubectl create deployment monnginx --image nginx
```

<br>

* exemple nginx :

```shell
kubectl create service nodeport monnginx --tcp 8080:80
```

<br>

* éditer notre pod

```shell
kubectl exec -ti monnginx-xxx /bin/bash
echo "instance 1" > /usr/share/nginx/html/index.html
```

-----------------------------------------------------------------

-> Scale horizontal <-


<br>

* CLI

```shell
kubectl scale deployment monnginx --replicas=2
```

<br>

* Edition du second pod

```shell
kubectl exec -ti monnginx-xxx /bin/bash
echo "instance 1" > /usr/share/nginx/html/index.html
```

<br>

* autoscale

```shell
kubectl autoscale deployment monnginx --min=2 --max=10
```
