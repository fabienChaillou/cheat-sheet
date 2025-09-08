## ApiServer

kuectl
* kube client
* kube-c-t-l...
* same as a library or a simple curl

kube apiServer
* RESTfull api: Representational State Transfert
* client/Server interface
* Verbs: GET / POST / PUT / DELETE / PATCH
* RBAC: Role Base ACcess
* Authentication & Authorization (OpenAID, cloud auth...)

* Authentication:
    * by user or internal apps (kubelet, kube-proxy): certificate TLS as authentication)
    * by pods: each pods can have a service account with a specific token (Authorization: Bearer <tocken>)

* Authorization
    * RBAC model: api / group / action

```yaml
kind: Role
apiVersion: rbac.authorization.k8s.io/v1
metadata:
    namespace: default
    name: pod-reader
rules:
- apiGroups: [""]
  resources: ["pods"]
  verbs: ["get", "watch", "list"]
```

kube apiServer & groups
* 2 kinds of groups:
    * core (alias legacy): main components /api/v1...
    * named groups: not main components
        /api/$GROUP_NAME/$VERSION

// TODO test
```shell
$ kubectl api-resources
```

kube apiServer & groups
* 3 version levels: kubectl api-resources
    * v1alpha<x>: experimental, can be change without notice
    * v1beta<x>: more stable, activate by default
    * v<x>: stable version, ensure backkward compatibility

* You can create your own group when you create your own resources !!

Necessite la creation d'un controller (watcher) pour les RCD

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition # CRD
metadata:
    name: myobject.foo.io
spec:
    group: foo.io
    versions:
    - name: v1
      served: true
      storage: true
    scope: Namespaced
    name:
      plural: myobjects
      singular: myobject
      kind: MyObject
      shortNames:
      - moj
```

Kubeconfig

```shell
~/.kube/config
echo $KUBECONFIG
```

1. clusters: name, tls certificates (CA)
2. contexts (connections):
   cluster/user/namespace
3. users: aythentication components

Generally base64 encoded

```yaml
apiVersion: v1
clusters:
- cluster:
    certificate-authority-data: xxx
    server: https://my-cluster.fr:6443
  name: mycluster
contexts:
- context:
    cluster: mycluster
    namespace: default
    user: foo
  name: admin@mycluster
current-context: admin@mycluster
kind: Config
preferences: {}
users:
- name: foo-admin
  user:
   client-certificate-data: 
   client-key-data: zzz
- name: other-user
  user:
     token: aaa
```
