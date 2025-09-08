## firt volumes

stetless (stocked etat)

Purposes of a volume ?
* when you kill/restart a container... prepare to lose datas
* kill/restart: errors, update image, update configuration...
* you need to persist datas: databases...
* or share datas: multi-container pods
* for example: key/value datas, static images, pther files, share a state to scale...

Volumes, different kinds ?
* configmaps/secrets (previously)
* ephemeral volumes
* direct disks
* distributed storage
* distributed storage
* Container Storage Interface (CSI)
* dynamics or not

Empty ? ephemeral
* when a pod is launched on node
    * an empty directory is created on it
    * available for all containers (if mounted)
    * share temporary satas: caches, shared files...
* datas are lost when the pd is removed/deleted

Few options
* medium: if memory that creates a tmpfs to mount
  the volume (so in memory volume) - default no
* sizeLimit: if memory medium that allows to limit the memory usage

```yaml
apiVesion: v1
kind: Pod
metadata:
    name: example-pod
spec:
    containers:
    - name: example-container
      image: nginx
      volumeMounts:
      - mountPath: "/cache"
        name: tmp-storage
    - name: alpine
      image: alpine
      command: ["/bin/sh", "-c', "--", "sleep inifinity"]
      volumeMounts:
      - mountPath: "/cache"
        name: tmp-storage
    volumes:
    - name: tmp-storage
      emptyDir: # {} ## default value
        medium: Memory
        sizeLimit: 1Gi
```

HostPath

Mount a host volume > be careful !!
* usually use affinity
+------+
| Pod |
|


Options
* Directory: Specifies an existing directory
* DirectoryOrCreate: Creates the directory if no exists
* file: Specifies an existing file
* FileOrCreate: Create a file if not exists
* Socket: Used for Unix sockets
* CharDevice: Specifies a character device
* BlockDevice: Specifies a block device.

Example

# and the pod

```shell
kubectl apply -f - <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: hostpath
spec:
  containers:
    - name: busybox
      image: busybox
      command: ["sleep", "3600"]
      volumeMounts:
        - mountPath: /usr/share/host-data
          name: host-volume
  volumes:
    - name: host-volume
      hostPath:
        path: /data
        type: DirectoryOrCreate
EOF
```

## Affinity example
    * based on the nodeName = pod specification
    * nodeName: "k0s10"

or
    * spec:nodeSelector:kubernetes.io/hostname: "k0s1"
      but many others affinity or antiAffinity (lables...)


# example postgresql

```shell
kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: postgres
spec:
  replicas: 1
  selector:
    matchLabels:
      app: postgres
  template:
    metadata:
      labels:
        app: postgres
    spec:
#      nodeName: "k0s2 ## OR
#      nodeSelector:
        kubernetes.io/hostname: k0s1
      containers:
        - name: postgres
          image: postgres:13
          env:
            - name: POSTGRES_USER
              value: "admin"
            - name: POSTGRES_PASSWORD
              value: "password"
            - name: POSTGRES_DB
              value: "testdb"
          ports:
            - containerPort: 5432
          volumeMounts:
            - mountPath: /var/lib/postgresql/data
              name: postgres-data
      volumes:
        - name: postgres-data
          hostPath:
            path: /data/postgres
            type: DirectoryOrCreate
EOF
```

# expose

```shell
kubectl expose deployment postgres --port 5432 --target-port 5432
```

# connect a client

```shell
kubectl run --rm -ti client --image=postgres:13 -- bash

## helper
## install iputils-ping
apt update # update libraries
apt install -y iputils-ping # install ping for trobulshooting

psql -h postgres -U admin -d testdb
CREATE TABLE xavki (id int);
\dt ## list tables
```

## NFS (Network File System)
**montage externe or distant**

Warning: limit of performance

* external server (added in k0s stack)
* install nfs
* restart/delete pods = remount same volume
* remove/change nodes = no data loss

Schemat
+--- worker ---+       +--- NFS ----+
|      Pod     |   =>  |    NFS     | 
+--------------+       +------------+

Options NFS
* server (IP or DNS)
* path

VolumeMounts:
* readOnly: true
* subPath: html
* subPathExpr: $(POD_NAME) # env var

```shell
# install nfs server on debian

sudo apt-get install -y nfs-kernel-server
sudo mkdir -p /srv/data
sudo chmod -R 777 /srv/data # à éviter et mettre des permissions restreints
echo "/srv/data 192.168.0.0/16(rw,sync,no_root_squash,no_subtree_check)" | sudo tee -a /etc/exports
sudo systemctl restart nfs-server rpcbind
sudo exportfs -a
echo 1 > /srv/data/index.html

# on the client

sudo apt install -y nfs-common
```

# pod nginx

```shell
apiVersion: v1
kind: Pod
metadata:
  name: webserver
spec:
  containers:
  - image: nginx
    name: nginx
    volumeMounts:
    - mountPath: /usr/share/nginx/html
      name: html
  volumes:
  - name: html
    nfs:
      server: 192.168.144.11
      path: /srv/data
```

## tooling
```shell
df -h # list les volumes a mount

sudo mount | grep empty
```

