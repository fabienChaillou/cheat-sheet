# PODMAN : INTRODUCTION


<br>

* management de conteneurs

* Podman = Pod Manager

* première release en 2018 (docker 2013)

* Podman supporté Redhat

* langage : Golang


---------------------------------------------------------------------------

<br>


Docker vs Podman :

	* Docker CLI > Docker Engine > ContainerD > RunC>  Kernel

	* Podman > RunC > Kernel

![podamVsDocker](static/podamn.jpg)

---------------------------------------------------------------------------

<br>

Définitions :

	* conteneur : processus actif (PID) et isolé (ressources, user...)

	* image : code et environnement du processus (stockage et partage)

<br>

* OCI compatible

https://github.com/opencontainers/image-spec



---------------------------------------------------------------------------

```shell
alias docker='podman'
```

---------------------------------------------------------------------------

<br>

podman generate kube c1 > c1.yaml
podman play kube c1.yaml

```shell
apiVersion: v1
kind: Pod
metadata:
  name: nginx
spec:
  containers:
  - name: webserver
    image: docker.io/nginx:latest
    ports:
    - containerPort: 80
```

---------------------------------------------------------------------------

<br>

Fonctionnalités

	* cli identique à docker

	* pods (multicontainers, hostname...)

	* endpoints

	* générateur manifests pods

	* accès distant

	* choix du container runtime (RunC, Crun)

---------------------------------------------------------------------------

<br>

Existe podman-compose :
https://github.com/containers/podman-compose

* installation

```shell
cat /etc/os-release
wget https://download.opensuse.org/repositories/devel:/kubic:/libcontainers:/stable/Debian_11/Release.key
cat Release.key | gpg --dearmor | sudo tee /etc/apt/trusted.gpg.d/libcontainers.gpg  >/dev/null
ls
echo "deb https://download.opensuse.org/repositories/devel:/kubic:/libcontainers:/stable/Debian_11/ /" | sudo tee /etc/apt/sources.list.d/libcontainers.list
echo "deb https://download.opensuse.org/repositories/devel:/kubic:/libcontainers:/stable/Debian_11/ /" | sudo tee /etc/apt/sources.list.d/libcontainers.list
sudo apt update
sudo apt install podman
```

* si warning

```shell
systemctl --user status dbus.socket
systemctl --user enable --now dbus.socket
systemctl --user status dbus.socket
```

-------------------------------------------------------------------------------

<br>

* version

```shell
podman --version
podman info
```

-------------------------------------------------------------------------------

<br>

* lister les conteneurs présents

```shell
podman ps
podman ps -a
```

-------------------------------------------------------------------------------

<br>

* créer un conteneur

```shell
podman create --name c1 docker.io/busybox ${cmd} ## sleep intinity

## verify processus
ps aux | grep sleep
```

-------------------------------------------------------------------------------

<br>

* démarrer/stopper un conteneur

```shell
podman start c1 ## start container
ps aux
podman stop c1 ## stop container
podman rm c1 ## remove container
```

-------------------------------------------------------------------------------

<br>

```shell
podman run -d --name c1 -p 8080:80 docker.io/nginx
podman ps 
podman stop c1
podman rm -f c1
```
