## doc commande line
```shell
kubectl explain pod.spec.containers

k create deployment nginx --image=nginx --dry-run=client -o yaml
```

## create deployement
```shell
k create $RESOURCE nginx --image=nginx --dry-run=client -o yaml

# Example with deployment
k create deployment nginx --image=nginx --dry-run=client -o yaml
```


## create pod resource
```shell
k run $NAME --image=nginx --dry-run=client -o yaml > pod.yaml
```

## edit resource
```shell
k edit $RESOURCE $NAME

# example
k edit deploy nginx
```

## label
```shell
k get pd --show-labels

k get pod -l apps=nginx
````
