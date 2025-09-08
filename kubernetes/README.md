## Formation Kubernetes

preparation CKA

## installation

Compilation:
https://kubernetes.io/docs/reference/kubectl/generated/kubectl_completion/

Alias:
https://github.com/ahmetb/kubectl-aliases
https://github.com/ahmetb/kubectl-aliases/blob/master/.kubectl_aliases

Cheatsheet:
https://kubernetes.io/fr/docs/reference/kubectl/cheatsheet/


## help cmd
```shell
watch kubectl get pods

watch kubectl get all -o wide ## foward all resources to namespace

while true;do curl ${ip}:${port};done

tail -n 100 -f /var/log/syslog ## Affiche les N dernières lignes du fichier.
```