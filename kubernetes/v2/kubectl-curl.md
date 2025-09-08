## kubectl & curl beginners

## exec container name into pod name
```shell
kubectl exec -it ${pod-name} -c ${container-name} -- sh | bash
```
